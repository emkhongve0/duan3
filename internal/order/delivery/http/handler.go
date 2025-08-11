package http

import (
	"e-commerce-backend/internal/order"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct{ orderUsecase order.OrderUsecaseInterface }

func NewOrderHandler(uc order.OrderUsecaseInterface) *OrderHandler {
	return &OrderHandler{orderUsecase: uc}
}

// getUserIDFromContext là một hàm tiện ích để lấy userID một cách nhất quán.
func (h *OrderHandler) getUserIDFromContext(c *gin.Context) (int64, bool) {
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		c.Error(apperror.ErrUnauthorized(nil))
		return 0, false
	}
	return claims.UserID, true
}

// CreateOrder godoc
// @Summary      Tạo đơn hàng mới từ giỏ hàng
// @Description  Xử lý checkout, tạo đơn hàng từ các sản phẩm trong giỏ hàng của người dùng. Thao tác này sẽ xóa giỏ hàng hiện tại.
// @Tags         Orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        order body order.CreateOrderRequest true "Thông tin địa chỉ giao hàng"
// @Success      201 {object} order.Order
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ hoặc giỏ hàng trống"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Router       /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req order.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// --- LOGIC MỚI: Kiểm tra Honeypot ---
	if req.ConfirmEmail != "" {
		// Phát hiện bot!
		// Ghi log lại để theo dõi (tùy chọn nhưng được khuyến khích)
		// h.logger.Warn("Honeypot triggered", zap.String("ip", c.ClientIP()))

		// Trả về một response thành công giả để đánh lừa bot.
		// Bot sẽ nghĩ rằng nó đã tạo đơn hàng thành công và không cố gắng tấn công nữa.
		c.JSON(http.StatusCreated, gin.H{"id": 0, "status": "pending_confirmation"}) // Trả về một đối tượng giả
		return
	}

	// Lấy userID từ context
	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	// Nếu không phải bot, tiếp tục xử lý như bình thường
	newOrder, err := h.orderUsecase.CreateOrderFromCart(c.Request.Context(), userID, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, newOrder)
}

// ListOrders godoc
// @Summary      (Client) Xem lịch sử đơn hàng
// @Description  Lấy danh sách tất cả các đơn hàng đã đặt của người dùng, có thể lọc theo trạng thái và ngày.
// @Tags         Orders
// @Security     BearerAuth
// @Produce      json
// @Param        status query string false "Lọc theo trạng thái đơn hàng (ví dụ: completed, cancelled)"
// @Param        from query string false "Lọc từ ngày (định dạng: YYYY-MM-DD)"
// @Param        to query string false "Lọc đến ngày (định dạng: YYYY-MM-DD)"
// @Success      200 {array} order.OrderResponse
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Router       /orders [get]
func (h *OrderHandler) ListOrders(c *gin.Context) {
	// 1. Lấy userID từ context (giữ nguyên logic của bạn)
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		c.Error(apperror.ErrUnauthorized(nil))
		return
	}
	userID := claims.UserID

	// 2. Đọc và xử lý các tham số lọc từ URL
	var filter order.ListUserOrdersFilter
	status := c.Query("status")
	if status != "" {
		filter.Status = &status
	}

	fromStr := c.Query("from")
	if fromStr != "" {
		if fromDate, err := time.Parse("2006-01-02", fromStr); err == nil {
			// Bắt đầu từ 00:00:00 của ngày `from`
			startOfDay := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, fromDate.Location())
			filter.From = &startOfDay
		}
	}

	toStr := c.Query("to")
	if toStr != "" {
		if toDate, err := time.Parse("2006-01-02", toStr); err == nil {
			// Kết thúc vào 23:59:59 của ngày `to` để bao gồm cả ngày đó
			endOfDay := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 23, 59, 59, 0, toDate.Location())
			filter.To = &endOfDay
		}
	}

	// 3. Gọi usecase với các tham số lọc
	orders, err := h.orderUsecase.ListUserOrders(c.Request.Context(), userID, filter)
	if err != nil {
		c.Error(apperror.ErrInternal(err))
		return
	}

	// 4. Chuyển đổi sang DTO để trả về (giữ nguyên logic vòng lặp của bạn)
	var res []order.OrderResponse
	for _, o := range orders {
		var itemsRes []order.OrderItemResponse
		for _, item := range o.Items {
			itemsRes = append(itemsRes, order.OrderItemResponse{
				ProductID: item.ProductVariantID,
				// ProductName sẽ cần join để lấy, tạm thời bỏ qua trong List view
				Quantity: item.Quantity,
				Price:    item.Price,
			})
		}

		// Xử lý các giá trị có thể là NULL từ CSDL
		var cancelReason *string
		if o.CancelReason.Valid {
			cancelReason = &o.CancelReason.String
		}
		var cancelledAt *time.Time
		if o.CancelledAt.Valid {
			cancelledAt = &o.CancelledAt.Time
		}

		res = append(res, order.OrderResponse{
			ID:              o.ID,
			OrderCode:       o.OrderCode, // <<< CẬP NHẬT
			UserID:          o.UserID,
			TotalAmount:     o.TotalAmount,
			Status:          o.Status,
			ShippingAddress: o.ShippingAddress,
			Items:           itemsRes,
			CreatedAt:       o.CreatedAt,
			CancelReason:    cancelReason, // <<< CẬP NHẬT
			CancelledAt:     cancelledAt,  // <<< CẬP NHẬT
		})
	}

	c.JSON(http.StatusOK, res)
}

// --- HÀM MỚI ---
// TrackOrderPublic godoc
// @Summary      Tra cứu thông tin đơn hàng (công khai)
// @Description  Cho phép người dùng tra cứu trạng thái đơn hàng bằng mã đơn và email/SĐT.
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Param        trackingInfo body order.TrackOrderRequest true "Thông tin tra cứu"
// @Success      200 {object} order.OrderPublicView
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      404 {object} apperror.AppError "Không tìm thấy đơn hàng"
// @Router       /orders/track [post]
func (h *OrderHandler) TrackOrderPublic(c *gin.Context) {
	var req order.TrackOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	view, err := h.orderUsecase.TrackOrderPublic(c.Request.Context(), req)
	if err != nil {
		c.Error(err) // Usecase đã trả về lỗi phù hợp (NotFound hoặc Internal)
		return
	}

	c.JSON(http.StatusOK, view)
}

// CancelOrder godoc
// @Summary      (Client) Hủy đơn hàng
// @Description  Cho phép người dùng hủy đơn hàng của chính họ nếu đơn hàng đang ở trạng thái "Chờ xác nhận".
// @Tags         Orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID của Đơn hàng"
// @Param        reason body order.CancelOrderRequest true "Lý do hủy đơn"
// @Success      204 "No Content"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ hoặc không thể hủy"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy đơn hàng"
// @Router       /orders/{id}/cancel [patch]
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	// Lấy userID từ context
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		c.Error(apperror.ErrUnauthorized(nil))
		return
	}
	userID := claims.UserID

	// Lấy orderID từ URL
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// Bind lý do từ body
	var req order.CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// Gọi usecase
	if err := h.orderUsecase.CancelOrder(c.Request.Context(), userID, orderID, req.Reason); err != nil {
		c.Error(err) // Usecase đã trả về lỗi nghiệp vụ phù hợp
		return
	}
	c.AbortWithStatus(http.StatusNoContent)
}

// RepeatOrder godoc
// @Summary      (Client) Mua lại đơn hàng
// @Description  Thêm tất cả sản phẩm từ một đơn hàng cũ vào giỏ hàng hiện tại.
// @Tags         Orders
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID của Đơn hàng cần mua lại"
// @Success      204 "No Content"
// @Failure      400 {object} apperror.AppError "Một trong các sản phẩm không thể thêm lại (ví dụ: hết hàng)"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy đơn hàng"
// @Router       /orders/{id}/repeat [post]
func (h *OrderHandler) RepeatOrder(c *gin.Context) {
	// Lấy userID từ context
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		c.Error(apperror.ErrUnauthorized(nil))
		return
	}
	userID := claims.UserID

	// Lấy orderID từ URL
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// Gọi usecase
	if err := h.orderUsecase.RepeatOrder(c.Request.Context(), userID, orderID); err != nil {
		c.Error(err) // Usecase đã trả về lỗi nghiệp vụ phù hợp
		return
	}

	c.Status(http.StatusNoContent)
}

// CreateReturnRequest godoc
// @Summary      (Client) Tạo yêu cầu trả hàng/hoàn tiền
// @Description  Gửi yêu cầu trả lại các sản phẩm từ một đơn hàng đã hoàn thành.
// @Tags         Orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID của Đơn hàng cần trả"
// @Param        returnRequest body order.CreateReturnRequest true "Thông tin chi tiết yêu cầu trả hàng"
// @Success      201 {object} order.ReturnRequest
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ hoặc đơn hàng không đủ điều kiện"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy đơn hàng"
// @Router       /orders/{id}/return [post]
func (h *OrderHandler) CreateReturnRequest(c *gin.Context) {
	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	var req order.CreateReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	result, err := h.orderUsecase.CreateReturnRequest(c.Request.Context(), userID, orderID, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

// --- HÀM MỚI ---
// RequestTrackingOTP godoc
// @Summary      (Public) Yêu cầu gửi mã OTP để tra cứu đơn hàng
// @Tags         Orders
// @Accept       json
// @Success      204 "No Content"
// @Router       /orders/track/request-otp [post]
func (h *OrderHandler) RequestTrackingOTP(c *gin.Context) {
	var req order.TrackOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	if err := h.orderUsecase.RequestTrackingOTP(c.Request.Context(), req); err != nil {
		// Kể cả khi không tìm thấy đơn hàng, vẫn trả về 204 để tránh lộ thông tin
		c.Status(http.StatusNoContent)
		return
	}

	c.Status(http.StatusNoContent)
}

// GenerateInvoice godoc
// @Summary      (Client) Tải hóa đơn PDF
// @Description  Tạo và trả về một file hóa đơn PDF cho một đơn hàng cụ thể.
// @Tags         Orders
// @Security     BearerAuth
// @Produce      application/pdf
// @Param        id   path      int  true  "ID của Đơn hàng"
// @Success      200 {file} file "Hóa đơn PDF"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy đơn hàng"
// @Router       /orders/{id}/invoice [get]
func (h *OrderHandler) GenerateInvoice(c *gin.Context) {
	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	pdf, err := h.orderUsecase.GenerateInvoice(c.Request.Context(), userID, orderID)
	if err != nil {
		c.Error(err)
		return
	}

	// Thiết lập header để trình duyệt hiểu đây là một file PDF cần tải xuống
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=invoice-%d.pdf", orderID))

	// Ghi nội dung của file PDF vào response
	if err := pdf.Output(c.Writer); err != nil {
		c.Error(apperror.ErrInternal(err))
	}
}
