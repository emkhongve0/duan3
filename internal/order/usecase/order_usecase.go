package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/internal/order"
	"e-commerce-backend/internal/otp"
	"e-commerce-backend/internal/platform/pdf"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/internal/voucher"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/generator"
	"fmt"
	"net/http"
	"time"

	"github.com/jung-kurt/gofpdf"
)

type OrderUsecase struct {
	orderRepo   order.OrderRepository
	cartUsecase cart.Usecase
	productRepo product.ProductRepository
	fsRepo      flashsale.Repository
	voucherUc   voucher.UsecaseInterface
	otpUc       otp.Usecase
}

// Cập nhật các tham số đầu vào cho đúng
func NewOrderUsecase(
	orderRepo order.OrderRepository,
	cartUsecase cart.Usecase,
	productRepo product.ProductRepository,
	fsRepo flashsale.Repository,
	voucherUc voucher.UsecaseInterface,
	otpUc otp.Usecase,
) order.OrderUsecaseInterface {
	return &OrderUsecase{
		orderRepo:   orderRepo,
		cartUsecase: cartUsecase,
		productRepo: productRepo,
		fsRepo:      fsRepo,
		voucherUc:   voucherUc,
		otpUc:       otpUc,
	}
}

// --- HÀM MỚI: Gửi yêu cầu OTP ---
func (uc *OrderUsecase) RequestTrackingOTP(ctx context.Context, req order.TrackOrderRequest) error {
	// 1. Kiểm tra xem đơn hàng có tồn tại với email/sđt đó không
	// === PHẦN SỬA LỖI: Thay "order" bằng "_" để bỏ qua biến không dùng đến ===
	_, err := uc.orderRepo.GetByCodeAndEmail(ctx, req.OrderCode, req.EmailOrPhone)
	if err != nil {
		// Trả về lỗi của repo (thường là NotFound)
		return err
	}

	// 2. Gọi OTP usecase để sinh và gửi mã
	return uc.otpUc.GenerateAndSend(ctx, otp.ContextOrderTracking, req.OrderCode, req.EmailOrPhone)
}

// Usecase chỉ chuẩn bị dữ liệu, Repository sẽ xử lý transaction.
func (uc *OrderUsecase) CreateOrderFromCart(ctx context.Context, userID int64, req order.CreateOrderRequest) (*order.Order, error) {
	// 1. Lấy thông tin giỏ hàng từ cartUsecase
	cartView, err := uc.cartUsecase.GetCartView(ctx, userID)
	if err != nil || cartView == nil || len(cartView.Items) == 0 {
		return nil, order.ErrCartIsEmpty
	}

	// 2. Xử lý Voucher (nếu có)
	var discountAmount float64
	var finalTotal float64 = cartView.TotalAmount
	var appliedVoucher *voucher.Voucher
	var appliedVoucherCode sql.NullString

	if req.VoucherCode != nil && *req.VoucherCode != "" {
		voucherResult, err := uc.voucherUc.ApplyToCart(ctx, userID, *req.VoucherCode)
		if err != nil {
			return nil, err
		}

		// Gọi hàm GetByCode đã được sửa lỗi
		v, _ := uc.voucherUc.GetByCode(ctx, *req.VoucherCode)
		appliedVoucher = v

		discountAmount = voucherResult.Discount
		finalTotal = voucherResult.FinalTotal
		appliedVoucherCode = sql.NullString{String: *req.VoucherCode, Valid: true}
	}

	// 3. Chuẩn bị dữ liệu cho đơn hàng (giữ nguyên)
	var orderItems []order.OrderItem
	for _, item := range cartView.Items {
		orderItems = append(orderItems, order.OrderItem{
			ProductVariantID:   item.ProductVariantID,
			Quantity:           item.Quantity,
			Price:              item.Price,
			FlashSaleProductID: item.FlashSaleProductID,
		})
	}

	prefix := time.Now().Format("060102")
	orderCode := generator.GenerateVoucherCode(prefix, 6)

	newOrder := &order.Order{
		UserID:             userID,
		OrderCode:          orderCode,
		SubTotal:           cartView.TotalAmount,
		DiscountAmount:     discountAmount,
		TotalAmount:        finalTotal,
		AppliedVoucherCode: appliedVoucherCode,
		Status:             order.StatusPendingConfirmation,
		ShippingAddress:    req.ShippingAddress,
		Items:              orderItems,
	}

	// 4. Giao cho Repository xử lý transaction
	if err := uc.orderRepo.Create(newOrder, appliedVoucher); err != nil {
		return nil, order.ErrCannotCreateOrder
	}

	return newOrder, nil
}

// --- HÀM MỚI: Logic tra cứu đơn hàng công khai ---
func (uc *OrderUsecase) TrackOrderPublic(ctx context.Context, req order.TrackOrderRequest) (*order.OrderPublicView, error) {
	// 0. Xác thực OTP
	isValid, err := uc.otpUc.Verify(ctx, otp.ContextOrderTracking, req.OrderCode, req.OTP) // req.OTP là trường mới
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if !isValid {
		return nil, order.ErrInvalidOTP
	}
	// 1. Tìm đơn hàng
	foundOrder, err := uc.orderRepo.GetByCodeAndEmail(ctx, req.OrderCode, req.EmailOrPhone)
	if err != nil {
		return nil, err // Trả về lỗi NotFound hoặc lỗi CSDL
	}

	// 2. Lấy lịch sử trạng thái
	history, err := uc.orderRepo.GetStatusHistory(ctx, foundOrder.ID)
	if err != nil {
		return nil, err // Lỗi CSDL
	}

	// 3. Chuyển đổi lịch sử sang dạng timeline
	var timeline []order.OrderTimelineEvent
	for _, h := range history {
		timeline = append(timeline, order.OrderTimelineEvent{
			Status:    h.Status,
			Timestamp: h.CreatedAt,
			Notes:     h.Notes,
		})
	}

	// 4. Tạo thông tin vận chuyển giả (mock data)
	shippingDetails := order.ShippingInfo{
		Provider:          "Giao Hàng Nhanh",
		TrackingCode:      fmt.Sprintf("GHN%d", foundOrder.ID),
		EstimatedDelivery: foundOrder.CreatedAt.Add(72 * time.Hour), // Dự kiến 3 ngày
	}

	// 5. Tạo DTO trả về cho client
	publicView := &order.OrderPublicView{
		OrderCode:       foundOrder.OrderCode,
		Status:          foundOrder.Status,
		ShippingDetails: shippingDetails,
		Timeline:        timeline,
		TotalAmount:     foundOrder.TotalAmount,
		// (Nếu cần, bạn có thể lấy và thêm order items vào đây)
	}

	return publicView, nil
}

func (uc *OrderUsecase) ListUserOrders(ctx context.Context, userID int64, filter order.ListUserOrdersFilter) ([]order.Order, error) {
	return uc.orderRepo.GetByUserID(ctx, userID, filter)
}

// CancelOrder xử lý logic hủy đơn hàng.
func (uc *OrderUsecase) CancelOrder(ctx context.Context, userID, orderID int64, reason string) error {
	// 1. Lấy thông tin đơn hàng
	orderToCancel, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err // Lỗi NotFound hoặc lỗi CSDL
	}

	// 2. Kiểm tra quyền sở hữu: user chỉ được hủy đơn của chính mình
	if orderToCancel.UserID != userID {
		return order.ErrForbidden // Tạo lỗi mới
	}

	// 3. Kiểm tra trạng thái: chỉ cho phép hủy khi đang "Chờ xác nhận"
	if orderToCancel.Status != order.StatusPendingConfirmation {
		return order.ErrCannotCancelOrder // Tạo lỗi mới
	}

	// 4. Gọi repository để cập nhật trạng thái
	return uc.orderRepo.UpdateStatus(ctx, orderID, order.StatusCancelled, &reason)
}

// RepeatOrder xử lý logic mua lại một đơn hàng cũ.
func (uc *OrderUsecase) RepeatOrder(ctx context.Context, userID, orderID int64) error {
	// 1. Lấy thông tin đơn hàng cũ, bao gồm cả các sản phẩm bên trong
	oldOrder, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err // Lỗi NotFound hoặc lỗi CSDL
	}

	// 2. Kiểm tra quyền sở hữu: user chỉ được mua lại đơn của chính mình
	if oldOrder.UserID != userID {
		return order.ErrForbidden
	}

	// 3. Lặp qua từng sản phẩm trong đơn hàng cũ và thêm lại vào giỏ hàng
	// Chúng ta tái sử dụng hoàn toàn logic của CartUsecase.
	// Điều này rất tốt vì nó sẽ tự động kiểm tra tồn kho, flash sale, v.v.
	for _, item := range oldOrder.Items {
		addToCartReq := cart.AddToCartRequest{
			ProductVariantID: item.ProductVariantID,
			Quantity:         item.Quantity,
		}
		// Lỗi ở đây có thể là do sản phẩm đã hết hàng, không còn tồn tại, v.v.
		if err := uc.cartUsecase.AddToCart(ctx, userID, addToCartReq); err != nil {
			// Trả về lỗi của sản phẩm đầu tiên gặp vấn đề
			return apperror.NewError(http.StatusBadRequest,
				fmt.Sprintf("Không thể thêm lại sản phẩm (ID biến thể: %d): %s", item.ProductVariantID, err.Error()),
				err,
			)
		}
	}

	return nil
}

// CreateReturnRequest xử lý logic tạo yêu cầu trả hàng.
func (uc *OrderUsecase) CreateReturnRequest(ctx context.Context, userID, orderID int64, req order.CreateReturnRequest) (*order.ReturnRequest, error) {
	// 1. Lấy thông tin đơn hàng gốc
	orderToReturn, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// 2. Kiểm tra quyền sở hữu
	if orderToReturn.UserID != userID {
		return nil, order.ErrForbidden
	}

	// 3. Kiểm tra trạng thái: Chỉ cho phép trả hàng khi đơn hàng đã "Hoàn thành"
	if orderToReturn.Status != order.StatusCompleted {
		return nil, order.ErrCannotReturnOrder
	}

	// (Bổ sung) Kiểm tra xem các order_item_id có hợp lệ và thuộc đơn hàng này không (tùy chọn nâng cao)

	// 4. Chuẩn bị dữ liệu để lưu
	newReturnRequest := &order.ReturnRequest{
		OrderID: orderID,
		UserID:  userID,
		Reason:  req.Reason,
		Status:  order.ReturnStatusPending, // Trạng thái ban đầu
	}

	for _, itemReq := range req.Items {
		newReturnRequest.Items = append(newReturnRequest.Items, order.ReturnRequestItem{
			OrderItemID: itemReq.OrderItemID,
			Quantity:    itemReq.Quantity,
		})
	}

	for _, imgURL := range req.ImageURLs {
		newReturnRequest.Images = append(newReturnRequest.Images, order.ReturnRequestImage{
			ImageURL: imgURL,
		})
	}

	// 5. Gọi repository để lưu
	if err := uc.orderRepo.CreateReturnRequest(ctx, newReturnRequest); err != nil {
		return nil, apperror.ErrInternal(err)
	}

	return newReturnRequest, nil
}

func (uc *OrderUsecase) GenerateInvoice(ctx context.Context, userID, orderID int64) (*gofpdf.Fpdf, error) {
	// Lấy thông tin đơn hàng, bao gồm cả items
	orderToPrint, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// Kiểm tra quyền sở hữu
	if orderToPrint.UserID != userID {
		return nil, order.ErrForbidden
	}

	// (Nâng cao: Lặp qua orderToPrint.Items và gọi productRepo để lấy tên sản phẩm)

	// Gọi service để tạo PDF
	return pdf.GenerateInvoice(orderToPrint)
}
