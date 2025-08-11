// file: internal/voucher/delivery/http/handler.go

package http

import (
	"e-commerce-backend/internal/user" // Cần để lấy claims
	"e-commerce-backend/internal/voucher"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"e-commerce-backend/pkg/logger"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type VoucherHandler struct {
	uc     voucher.UsecaseInterface
	logger logger.Logger
}

func NewVoucherHandler(uc voucher.UsecaseInterface, logger logger.Logger) *VoucherHandler {
	return &VoucherHandler{uc: uc, logger: logger}
}

// Create godoc
// @Summary      (Admin) Tạo mã giảm giá mới
// @Description  Tạo một mã giảm giá mới với các điều kiện đi kèm.
// @Tags         Vouchers (Admin)
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        voucher body voucher.CreateVoucherRequest true "Thông tin mã giảm giá"
// @Success      201 {object} voucher.Voucher
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      409 {object} apperror.AppError "Mã giảm giá đã tồn tại"
// @Router       /vouchers [post]
func (h *VoucherHandler) Create(c *gin.Context) {
	var req voucher.CreateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	v, err := h.uc.Create(c.Request.Context(), req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, v)
}

// ApplyToCart godoc
// @Summary      (Client) Áp dụng mã giảm giá vào giỏ hàng
// @Description  Kiểm tra và áp dụng một mã giảm giá vào giỏ hàng hiện tại của người dùng.
// @Tags         Cart
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        voucher body voucher.ApplyVoucherRequest true "Mã giảm giá"
// @Success      200 {object} voucher.ApplyVoucherResponse "Kết quả áp dụng mã giảm giá"
// @Failure      400 {object} apperror.AppError "Mã không hợp lệ hoặc không đủ điều kiện"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Router       /cart/apply-voucher [post]
func (h *VoucherHandler) ApplyToCart(c *gin.Context) {
	// Log khi bắt đầu xử lý request
	h.logger.Info("Bắt đầu xử lý request ApplyToCart")

	var req voucher.ApplyVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Log chi tiết lỗi binding dữ liệu từ request body
		h.logger.Error("Lỗi khi binding JSON cho ApplyToCart", err,
			zap.String("remote_addr", c.ClientIP()),
		)
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// Lấy userID từ context, nhất quán với các handler khác
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		// Log lỗi nghiêm trọng: middleware auth có vấn đề hoặc request không qua middleware
		h.logger.Error("Không thể lấy thông tin user (claims) từ context", nil,
			zap.String("remote_addr", c.ClientIP()),
		)
		c.Error(apperror.ErrUnauthorized(nil))
		return
	}
	userID := claims.UserID

	// Log thông tin request đã được parse thành công
	h.logger.Info("Đã nhận và parse request ApplyToCart thành công",
		zap.Int64("user_id", userID),
		zap.String("voucher_code", req.Code),
	)

	// Gọi xuống tầng usecase để xử lý logic nghiệp vụ
	res, err := h.uc.ApplyToCart(c.Request.Context(), userID, req.Code)
	if err != nil {
		// Log lỗi trả về từ tầng usecase (thường là lỗi nghiệp vụ)
		// Dùng Warn vì đây thường không phải lỗi hệ thống mà là do người dùng (nhập sai mã, hết hạn,...)
		h.logger.Warn("Xảy ra lỗi nghiệp vụ khi áp dụng voucher",
			zap.Int64("user_id", userID),
			zap.String("voucher_code", req.Code),
			zap.Error(err),
		)
		c.Error(err)
		return
	}

	// Log khi đã xử lý thành công và chuẩn bị trả về response
	h.logger.Info("Áp dụng voucher thành công ở tầng handler",
		zap.Int64("user_id", userID),
		zap.String("voucher_code", req.Code),
		zap.Float64("discount_amount", res.Discount),
	)
	c.JSON(http.StatusOK, res)
}

// UpdateStatus godoc
// @Summary      (Admin) Cập nhật trạng thái voucher
// @Description  Kích hoạt hoặc vô hiệu hóa một mã giảm giá.
// @Tags         Vouchers (Admin)
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Voucher ID"
// @Param        status body voucher.UpdateVoucherStatusRequest true "Trạng thái mới"
// @Success      204 "No Content"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      404 {object} apperror.AppError "Không tìm thấy voucher"
// @Router       /vouchers/{id}/status [patch]
func (h *VoucherHandler) UpdateStatus(c *gin.Context) {
	// Lấy voucherID từ URL
	voucherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(errors.New("invalid voucher id")))
		return
	}

	// Bind request body
	var req voucher.UpdateVoucherStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// Gọi usecase
	if err := h.uc.UpdateStatus(c.Request.Context(), voucherID, req.IsActive); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ListAvailable godoc
// @Summary      (Client) Lấy danh sách voucher có thể sử dụng
// @Description  Trả về danh sách các voucher còn hiệu lực và người dùng chưa sử dụng.
// @Tags         Vouchers
// @Security     BearerAuth
// @Produce      json
// @Success      200 {array} voucher.VoucherPublicView
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Router       /vouchers [get]
func (h *VoucherHandler) ListAvailable(c *gin.Context) {
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		c.Error(apperror.ErrUnauthorized(nil))
		return
	}

	vouchers, err := h.uc.ListAvailableForUser(c.Request.Context(), claims.UserID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, vouchers)
}

// BulkCreate godoc
// @Summary      (Admin) Tạo voucher hàng loạt
// @Description  Tạo ra nhiều mã giảm giá duy nhất theo một cấu hình chung.
// @Tags         Vouchers (Admin)
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        bulk_request body voucher.BulkCreateVoucherRequest true "Thông tin chung cho các voucher"
// @Success      201 {object} voucher.BulkCreateVoucherResponse "Kết quả tạo hàng loạt"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Router       /vouchers/bulk [post]
func (h *VoucherHandler) BulkCreate(c *gin.Context) {
	var req voucher.BulkCreateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	res, err := h.uc.BulkCreate(c.Request.Context(), req)
	if err != nil {
		c.Error(err) // Nếu có lỗi không mong muốn từ usecase
		return
	}

	c.JSON(http.StatusCreated, res)
}

// Update godoc
// @Summary      (Admin) Cập nhật chi tiết voucher
// @Description  Sửa toàn bộ thông tin của một voucher.
// @Tags         Vouchers (Admin)
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Voucher ID"
// @Param        voucher body voucher.UpdateVoucherRequest true "Thông tin voucher mới"
// @Success      200 {object} voucher.Voucher
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      404 {object} apperror.AppError "Không tìm thấy voucher"
// @Router       /vouchers/{id} [put]
func (h *VoucherHandler) Update(c *gin.Context) {
	voucherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(errors.New("invalid voucher id")))
		return
	}

	var req voucher.UpdateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	updatedVoucher, err := h.uc.Update(c.Request.Context(), voucherID, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, updatedVoucher)
}

// Delete godoc
// @Summary      (Admin) Xóa voucher
// @Description  Xóa vĩnh viễn một voucher khỏi hệ thống.
// @Tags         Vouchers (Admin)
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Voucher ID"
// @Success      204 "No Content"
// @Failure      404 {object} apperror.AppError "Không tìm thấy voucher"
// @Router       /vouchers/{id} [delete]
func (h *VoucherHandler) Delete(c *gin.Context) {
	voucherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(errors.New("invalid voucher id")))
		return
	}

	if err := h.uc.Delete(c.Request.Context(), voucherID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
