// file: internal/voucher/usecase/voucher_usecase.go

package usecase

import (
	"context"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/voucher"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/generator"
	"e-commerce-backend/pkg/logger"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type VoucherUsecase struct {
	voucherRepo voucher.RepositoryInterface
	cartUsecase cart.Usecase // Phụ thuộc vào CartUsecase
	logger      logger.Logger
}

// NewVoucherUsecase tạo một instance mới của VoucherUsecase.
func NewVoucherUsecase(voucherRepo voucher.RepositoryInterface, cartUsecase cart.Usecase, logger logger.Logger) voucher.UsecaseInterface {
	return &VoucherUsecase{
		voucherRepo: voucherRepo,
		cartUsecase: cartUsecase,
		logger:      logger,
	}
}

// --- Logic cho Admin ---

func (uc *VoucherUsecase) Create(ctx context.Context, req voucher.CreateVoucherRequest) (*voucher.Voucher, error) {
	// --- LOGIC MỚI: SINH MÃ NẾU CẦN ---
	if req.AutoGenerate {
		if req.CodeLength == 0 {
			req.CodeLength = 6 // Giá trị mặc định
		}

		// Vòng lặp để đảm bảo mã sinh ra là duy nhất
		for i := 0; i < 5; i++ { // Thử tối đa 5 lần
			generatedCode := generator.GenerateVoucherCode(req.CodePrefix, req.CodeLength)

			// Kiểm tra xem mã vừa sinh đã tồn tại chưa
			existing, err := uc.voucherRepo.GetByCode(ctx, generatedCode)
			if err != nil {
				return nil, voucher.ErrCannotCreateVoucher
			}
			// Nếu không tìm thấy, mã này hợp lệ
			if existing == nil {
				req.Code = generatedCode
				break
			}
		}
		// Nếu sau 5 lần vẫn trùng, báo lỗi
		if req.Code == "" {
			return nil, apperror.NewError(http.StatusInternalServerError, "Không thể sinh được mã giảm giá duy nhất, vui lòng thử lại.", nil)
		}
	}
	// 1. Kiểm tra xem mã voucher đã tồn tại chưa
	existing, err := uc.voucherRepo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, voucher.ErrCannotCreateVoucher
	}
	if existing != nil {
		return nil, voucher.ErrVoucherCodeExists
	}

	// 2. Tạo đối tượng voucher từ request
	newVoucher := &voucher.Voucher{
		Code:          req.Code,
		Type:          req.Type,
		Value:         req.Value,
		MinOrderValue: req.MinOrderValue,
		MaxDiscount:   req.MaxDiscount,
		Quantity:      req.Quantity,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		Description:   req.Description, // Thêm description
		ApplyTo:       req.ApplyTo,
		ProductIDs:    req.ProductIDs,
		CategoryIDs:   req.CategoryIDs,
	}

	// 3. Gọi repository để lưu vào CSDL
	if err := uc.voucherRepo.Create(ctx, newVoucher); err != nil {
		return nil, voucher.ErrCannotCreateVoucher
	}
	return newVoucher, nil
}

// BulkCreate tạo ra nhiều voucher trong một lần.
func (uc *VoucherUsecase) BulkCreate(ctx context.Context, req voucher.BulkCreateVoucherRequest) (*voucher.BulkCreateVoucherResponse, error) {
	var successfulCodes []string
	var failedCount int

	// Lặp qua số lượng voucher cần tạo
	for i := 0; i < req.NumberOfVouchers; i++ {
		// Tạo một request đơn lẻ từ request hàng loạt
		// Mã sẽ được sinh tự động
		singleReq := voucher.CreateVoucherRequest{
			Type:          req.Type,
			Value:         req.Value,
			MinOrderValue: req.MinOrderValue,
			Quantity:      req.Quantity,
			StartTime:     req.StartTime,
			EndTime:       req.EndTime,
			Description:   req.Description,
			ApplyTo:       req.ApplyTo,
			ProductIDs:    req.ProductIDs,
			CategoryIDs:   req.CategoryIDs,
			AutoGenerate:  true, // Luôn tự động sinh mã
			CodePrefix:    req.CodePrefix,
			CodeLength:    req.CodeLength,
		}

		// Gọi hàm Create đã có để tạo từng voucher
		createdVoucher, err := uc.Create(ctx, singleReq)
		if err != nil {
			// Nếu có lỗi, tăng biến đếm lỗi và tiếp tục
			failedCount++
			continue
		}

		// Nếu thành công, lưu lại mã đã tạo
		successfulCodes = append(successfulCodes, createdVoucher.Code)
	}

	// Tạo response trả về
	res := &voucher.BulkCreateVoucherResponse{
		SuccessfulCreations: len(successfulCodes),
		FailedCreations:     failedCount,
		GeneratedCodes:      successfulCodes,
	}

	return res, nil
}

// UpdateStatus cập nhật trạng thái của voucher.
func (uc *VoucherUsecase) UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error {
	// Chỉ cần gọi xuống repository để thực hiện việc cập nhật
	return uc.voucherRepo.UpdateStatus(ctx, voucherID, isActive)
}

// --- Logic cho Client ---

// ApplyToCart kiểm tra và áp dụng voucher cho giỏ hàng của người dùng.
func (uc *VoucherUsecase) ApplyToCart(ctx context.Context, userID int64, code string) (*voucher.ApplyVoucherResponse, error) {
	// Log khi bắt đầu xử lý
	uc.logger.Info("Bắt đầu xử lý áp dụng voucher",
		zap.Int64("user_id", userID),
		zap.String("code", code),
	)

	// --- Bước 1: Lấy thông tin giỏ hàng và voucher ---
	cartView, err := uc.cartUsecase.GetCartView(ctx, userID)
	if err != nil || cartView == nil {
		uc.logger.Warn("Không tìm thấy giỏ hàng của người dùng", zap.Int64("user_id", userID), zap.Error(err))
		return nil, cart.ErrCartNotFound
	}

	v, err := uc.voucherRepo.GetByCode(ctx, code)
	if err != nil {
		// Lỗi hệ thống khi truy vấn CSDL
		uc.logger.Error("Lỗi hệ thống khi lấy voucher từ CSDL", err, zap.String("code", code))
		return nil, err
	}
	if v == nil {
		uc.logger.Warn("Người dùng áp dụng voucher không tồn tại", zap.Int64("user_id", userID), zap.String("code", code))
		return nil, voucher.ErrVoucherNotFound
	}

	voucherFields := []zap.Field{
		zap.Int64("user_id", userID),
		zap.Int64("voucher_id", v.ID),
		zap.String("code", v.Code),
	}

	// --- Bước 2: Validate voucher ---
	now := time.Now()
	if !v.IsActive {
		uc.logger.Warn("Voucher không hoạt động", voucherFields...)
		return nil, voucher.ErrVoucherNotFound
	}
	if now.Before(v.StartTime) {
		uc.logger.Warn("Voucher chưa bắt đầu", voucherFields...)
		return nil, voucher.ErrVoucherNotStarted
	}
	if now.After(v.EndTime) {
		uc.logger.Warn("Voucher đã hết hạn", voucherFields...)
		return nil, voucher.ErrVoucherExpired
	}
	if v.UsedQuantity >= v.Quantity {
		uc.logger.Warn("Voucher đã hết lượt sử dụng", voucherFields...)
		return nil, voucher.ErrVoucherOutOfStock
	}

	// --- Bước 3: Kiểm tra giới hạn sử dụng theo người dùng ---
	hasUsed, err := uc.voucherRepo.HasUserUsedVoucher(ctx, userID, v.ID)
	if err != nil {
		uc.logger.Error("Lỗi hệ thống khi kiểm tra lịch sử sử dụng voucher", err, voucherFields...)
		return nil, err
	}
	if hasUsed {
		uc.logger.Warn("Người dùng đã sử dụng voucher này", voucherFields...)
		return nil, voucher.ErrVoucherAlreadyUsedByUser
	}

	// --- Bước 4: Tính tổng giá trị các sản phẩm được áp dụng ---
	applicableAmount := 0.0
	if v.ApplyTo == voucher.ApplyToAll {
		applicableAmount = cartView.TotalAmount
	} else {
		var productIDsInCart []int64
		for _, item := range cartView.Items {
			productIDsInCart = append(productIDsInCart, item.ProductID)
		}

		productCategoryMap, err := uc.voucherRepo.GetProductCategories(ctx, productIDsInCart)
		if err != nil {
			uc.logger.Error("Lỗi hệ thống khi lấy danh mục sản phẩm", err, voucherFields...)
			return nil, err
		}

		applicableProductIDs := make(map[int64]bool)
		for _, id := range v.ProductIDs {
			applicableProductIDs[id] = true
		}
		applicableCategoryIDs := make(map[int64]bool)
		for _, id := range v.CategoryIDs {
			applicableCategoryIDs[id] = true
		}

		for _, item := range cartView.Items {
			isApplicable := false
			if v.ApplyTo == voucher.ApplyToSpecificProducts {
				if applicableProductIDs[item.ProductID] {
					isApplicable = true
				}
			} else if v.ApplyTo == voucher.ApplyToSpecificCategories {
				if categories, ok := productCategoryMap[item.ProductID]; ok {
					for _, catID := range categories {
						if applicableCategoryIDs[catID] {
							isApplicable = true
							break
						}
					}
				}
			}
			if isApplicable {
				applicableAmount += item.Subtotal
			}
		}
	}

	if applicableAmount == 0 && v.ApplyTo != voucher.ApplyToAll {
		uc.logger.Warn("Không có sản phẩm nào hợp lệ để áp dụng voucher", voucherFields...)
		return nil, voucher.ErrNoApplicableProducts
	}

	// --- Bước 5: Validate điều kiện tối thiểu ---
	if applicableAmount < v.MinOrderValue {
		uc.logger.Warn("Đơn hàng không đủ giá trị tối thiểu",
			append(voucherFields,
				zap.Float64("applicable_amount", applicableAmount),
				zap.Float64("min_order_value", v.MinOrderValue),
			)...,
		)
		return nil, voucher.ErrVoucherMinOrderValue
	}

	// --- Bước 6: Tính toán số tiền được giảm ---
	var discount float64
	if v.Type == voucher.Percentage {
		discount = applicableAmount * v.Value
		if v.MaxDiscount > 0 && discount > v.MaxDiscount {
			uc.logger.Info("Mức giảm giá đã được điều chỉnh về mức tối đa",
				append(voucherFields,
					zap.Float64("original_discount", discount),
					zap.Float64("max_discount", v.MaxDiscount),
				)...,
			)
			discount = v.MaxDiscount
		}
	} else {
		discount = v.Value
	}

	finalTotal := cartView.TotalAmount - discount
	if finalTotal < 0 {
		finalTotal = 0
	}

	// --- Bước 7: Tạo response và ghi log thành công ---
	res := &voucher.ApplyVoucherResponse{
		OriginalTotal: cartView.TotalAmount,
		Discount:      discount,
		FinalTotal:    finalTotal,
		VoucherCode:   v.Code,
		IsValid:       true,
		Message:       "Áp dụng mã giảm giá thành công.",
	}

	uc.logger.Info("Áp dụng voucher thành công",
		append(voucherFields,
			zap.Float64("discount_amount", discount),
			zap.Float64("final_total", finalTotal),
		)...,
	)

	return res, nil
}

// ListAvailableForUser trả về danh sách các voucher mà người dùng có thể sử dụng.
func (uc *VoucherUsecase) ListAvailableForUser(ctx context.Context, userID int64) ([]voucher.VoucherPublicView, error) {
	vouchers, err := uc.voucherRepo.FindAllAvailableForUser(ctx, userID, time.Now())
	if err != nil {
		return nil, err
	}

	// Chuyển đổi từ model Voucher sang DTO VoucherPublicView để không lộ các thông tin nhạy cảm
	publicVouchers := make([]voucher.VoucherPublicView, len(vouchers))
	for i, v := range vouchers {
		publicVouchers[i] = voucher.VoucherPublicView{
			Code:          v.Code,
			Value:         v.Value,
			Type:          v.Type,
			Description:   v.Description,
			MinOrderValue: v.MinOrderValue,
			EndTime:       v.EndTime,
		}
	}

	return publicVouchers, nil
}

// Update cập nhật thông tin chi tiết của một voucher.
func (uc *VoucherUsecase) Update(ctx context.Context, voucherID int64, req voucher.UpdateVoucherRequest) (*voucher.Voucher, error) {
	// Lấy voucher hiện tại để đảm bảo nó tồn tại
	existingVoucher, err := uc.voucherRepo.GetByID(ctx, voucherID)
	if err != nil {
		return nil, err
	}

	// Cập nhật các trường
	existingVoucher.Type = req.Type
	existingVoucher.Value = req.Value
	existingVoucher.MinOrderValue = req.MinOrderValue
	existingVoucher.MaxDiscount = req.MaxDiscount
	existingVoucher.Quantity = req.Quantity
	existingVoucher.StartTime = req.StartTime
	existingVoucher.EndTime = req.EndTime
	existingVoucher.Description = req.Description
	existingVoucher.IsActive = req.IsActive
	existingVoucher.ApplyTo = req.ApplyTo
	existingVoucher.ProductIDs = req.ProductIDs
	existingVoucher.CategoryIDs = req.CategoryIDs

	// Gọi repository để lưu
	if err := uc.voucherRepo.Update(ctx, existingVoucher); err != nil {
		return nil, err
	}

	return existingVoucher, nil
}

// Delete xóa một voucher.
func (uc *VoucherUsecase) Delete(ctx context.Context, voucherID int64) error {
	// Chỉ cần gọi xuống repository
	return uc.voucherRepo.Delete(ctx, voucherID)
}

// GetByCode là một hàm pass-through đơn giản để lấy thông tin voucher.
func (uc *VoucherUsecase) GetByCode(ctx context.Context, code string) (*voucher.Voucher, error) {
	return uc.voucherRepo.GetByCode(ctx, code)
}
