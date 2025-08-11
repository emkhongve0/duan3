package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/voucher"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// ========= MOCKS =========

// mockVoucherRepository giả lập RepositoryInterface.
type mockVoucherRepository struct {
	mock.Mock
}

func (m *mockVoucherRepository) Create(ctx context.Context, v *voucher.Voucher) error {
	args := m.Called(ctx, v)
	if v != nil {
		v.ID = 1
	}
	return args.Error(0)
}

func (m *mockVoucherRepository) GetByCode(ctx context.Context, code string) (*voucher.Voucher, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.Voucher), args.Error(1)
}

func (m *mockVoucherRepository) GetByID(ctx context.Context, id int64) (*voucher.Voucher, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.Voucher), args.Error(1)
}

func (m *mockVoucherRepository) Update(ctx context.Context, v *voucher.Voucher) error {
	args := m.Called(ctx, v)
	return args.Error(0)
}

func (m *mockVoucherRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockVoucherRepository) IncrementUsage(tx *sql.Tx, id int64) error {
	args := m.Called(tx, id)
	return args.Error(0)
}

func (m *mockVoucherRepository) UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error {
	args := m.Called(ctx, voucherID, isActive)
	return args.Error(0)
}

func (m *mockVoucherRepository) FindAllAvailableForUser(ctx context.Context, userID int64, now time.Time) ([]voucher.Voucher, error) {
	args := m.Called(ctx, userID, now)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]voucher.Voucher), args.Error(1)
}

func (m *mockVoucherRepository) GetProductCategories(ctx context.Context, productIDs []int64) (map[int64][]int64, error) {
	args := m.Called(ctx, productIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[int64][]int64), args.Error(1)
}

func (m *mockVoucherRepository) HasUserUsedVoucher(ctx context.Context, userID int64, voucherID int64) (bool, error) {
	args := m.Called(ctx, userID, voucherID)
	return args.Bool(0), args.Error(1)
}

// mockCartUsecase giả lập cart.Usecase.
type mockCartUsecase struct {
	mock.Mock
}

func (m *mockCartUsecase) GetCartView(ctx context.Context, userID int64) (*cart.CartView, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*cart.CartView), args.Error(1)
}

func (m *mockCartUsecase) UpdateItemQuantity(ctx context.Context, userID, cartItemID int64, quantity int) error {
	args := m.Called(ctx, userID, cartItemID, quantity)
	return args.Error(0)
}

func (m *mockCartUsecase) RemoveItem(ctx context.Context, userID, cartItemID int64) error {
	args := m.Called(ctx, userID, cartItemID)
	return args.Error(0)
}
func (m *mockCartUsecase) AddToCart(ctx context.Context, userID int64, req cart.AddToCartRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
}

// mockLogger là logger giả để không in log khi chạy test.
type mockLogger struct{}

func (m *mockLogger) Info(msg string, fields ...zap.Field)             {}
func (m *mockLogger) Error(msg string, err error, fields ...zap.Field) {}
func (m *mockLogger) Warn(msg string, fields ...zap.Field)             {}
func (m *mockLogger) Debug(msg string, fields ...zap.Field)            {}
func (m *mockLogger) Fatal(msg string, err error, fields ...zap.Field) {}
func (m *mockLogger) Sync() error                                      { return nil }

// Helper setup
func setupTestUsecase() (voucher.UsecaseInterface, *mockVoucherRepository, *mockCartUsecase) {
	mockRepo := new(mockVoucherRepository)
	mockCartUC := new(mockCartUsecase)
	mockLog := new(mockLogger)
	usecase := NewVoucherUsecase(mockRepo, mockCartUC, mockLog)
	return usecase, mockRepo, mockCartUC
}

// ========= TEST CASES =========

func TestVoucherUsecase_Create(t *testing.T) {
	usecase, mockRepo, _ := setupTestUsecase()
	ctx := context.Background()

	t.Run("Tạo voucher thành công với mã nhập tay", func(t *testing.T) {
		req := voucher.CreateVoucherRequest{Code: "SALE50K" /* ... các trường khác */}
		mockRepo.On("GetByCode", ctx, req.Code).Return(nil, nil).Once()
		mockRepo.On("Create", ctx, mock.AnythingOfType("*voucher.Voucher")).Return(nil).Once()

		createdVoucher, err := usecase.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, createdVoucher)
		assert.Equal(t, req.Code, createdVoucher.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Tạo voucher thành công với mã tự sinh", func(t *testing.T) {
		usecase, mockRepo, _ := setupTestUsecase()
		req := voucher.CreateVoucherRequest{AutoGenerate: true, CodePrefix: "TET", CodeLength: 8}

		// === SỬA LỖI: Bỏ .Once() để cho phép gọi nhiều lần, hoặc dùng .Twice() ===
		// Giả lập rằng cả hai lần kiểm tra mã đều không tìm thấy (mã hợp lệ).
		mockRepo.On("GetByCode", ctx, mock.AnythingOfType("string")).Return(nil, nil)

		mockRepo.On("Create", ctx, mock.AnythingOfType("*voucher.Voucher")).Return(nil).Once()

		createdVoucher, err := usecase.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, createdVoucher)
		assert.Contains(t, createdVoucher.Code, "TET-")
		// AssertExpectations sẽ tự động kiểm tra xem các mock đã được gọi đúng số lần chưa
		mockRepo.AssertExpectations(t)
	})

	t.Run("Thất bại do mã đã tồn tại", func(t *testing.T) {
		usecase, mockRepo, _ := setupTestUsecase()
		req := voucher.CreateVoucherRequest{Code: "EXISTING"}
		mockRepo.On("GetByCode", ctx, req.Code).Return(&voucher.Voucher{}, nil).Once()

		_, err := usecase.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, voucher.ErrVoucherCodeExists, err)
		mockRepo.AssertExpectations(t)
	})
}

// ... (Các bài test khác giữ nguyên) ...
func TestVoucherUsecase_BulkCreate(t *testing.T) {
	usecase, mockRepo, _ := setupTestUsecase()
	ctx := context.Background()
	req := voucher.BulkCreateVoucherRequest{NumberOfVouchers: 3, CodePrefix: "BULK"}

	// Giả lập việc tạo 3 mã đều thành công
	mockRepo.On("GetByCode", ctx, mock.AnythingOfType("string")).Return(nil, nil)
	mockRepo.On("Create", ctx, mock.AnythingOfType("*voucher.Voucher")).Return(nil).Times(3)

	res, err := usecase.BulkCreate(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, 3, res.SuccessfulCreations)
	assert.Equal(t, 0, res.FailedCreations)
	assert.Len(t, res.GeneratedCodes, 3)
	mockRepo.AssertExpectations(t)
}

func TestVoucherUsecase_Update(t *testing.T) {
	usecase, mockRepo, _ := setupTestUsecase()
	ctx := context.Background()
	voucherID := int64(1)
	req := voucher.UpdateVoucherRequest{Description: "Mô tả mới"}

	mockRepo.On("GetByID", ctx, voucherID).Return(&voucher.Voucher{ID: voucherID}, nil).Once()
	mockRepo.On("Update", ctx, mock.AnythingOfType("*voucher.Voucher")).Return(nil).Once()

	updatedVoucher, err := usecase.Update(ctx, voucherID, req)

	assert.NoError(t, err)
	assert.Equal(t, "Mô tả mới", updatedVoucher.Description)
	mockRepo.AssertExpectations(t)
}

func TestVoucherUsecase_Delete(t *testing.T) {
	usecase, mockRepo, _ := setupTestUsecase()
	ctx := context.Background()
	voucherID := int64(1)

	mockRepo.On("Delete", ctx, voucherID).Return(nil).Once()

	err := usecase.Delete(ctx, voucherID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestVoucherUsecase_ApplyToCart(t *testing.T) {
	usecase, mockRepo, mockCartUC := setupTestUsecase()
	ctx := context.Background()
	userID := int64(1)

	t.Run("Thành công - Giảm giá phần trăm với giới hạn max_discount", func(t *testing.T) {
		mockVoucher := &voucher.Voucher{
			ID:           1,
			IsActive:     true,
			StartTime:    time.Now().Add(-time.Hour),
			EndTime:      time.Now().Add(time.Hour),
			Type:         voucher.Percentage,
			Value:        0.1,
			MaxDiscount:  40000,
			Quantity:     100,
			UsedQuantity: 0,
			ApplyTo:      voucher.ApplyToAll, // ✅ Tránh gọi GetProductCategories
		}
		mockCart := &cart.CartView{TotalAmount: 500000}

		mockCartUC.On("GetCartView", ctx, userID).Return(mockCart, nil).Once()
		mockRepo.On("GetByCode", ctx, "MAX").Return(mockVoucher, nil).Once()
		mockRepo.On("HasUserUsedVoucher", ctx, userID, mockVoucher.ID).Return(false, nil).Once()

		res, err := usecase.ApplyToCart(ctx, userID, "MAX")

		assert.NoError(t, err)
		assert.Equal(t, float64(40000), res.Discount)
		assert.Equal(t, float64(460000), res.FinalTotal)
	})

	t.Run("Thất bại - Đã sử dụng voucher", func(t *testing.T) {
		mockVoucher := &voucher.Voucher{
			ID:           2,
			IsActive:     true,
			StartTime:    time.Now().Add(-time.Hour),
			EndTime:      time.Now().Add(time.Hour),
			Quantity:     10,
			UsedQuantity: 5, // ✅ chưa hết lượt
			ApplyTo:      voucher.ApplyToAll,
		}
		mockCartUC.On("GetCartView", ctx, userID).Return(&cart.CartView{}, nil).Once()
		mockRepo.On("GetByCode", ctx, "USED").Return(mockVoucher, nil).Once()
		mockRepo.On("HasUserUsedVoucher", ctx, userID, mockVoucher.ID).Return(true, nil).Once() // User đã dùng

		_, err := usecase.ApplyToCart(ctx, userID, "USED")

		assert.Error(t, err)
		assert.Equal(t, voucher.ErrVoucherAlreadyUsedByUser, err)
	})

	t.Run("Thất bại - Không có sản phẩm phù hợp", func(t *testing.T) {
		mockVoucher := &voucher.Voucher{
			ID:           3,
			IsActive:     true,
			StartTime:    time.Now().Add(-time.Hour),
			EndTime:      time.Now().Add(time.Hour),
			Quantity:     10,
			UsedQuantity: 0,
			ApplyTo:      voucher.ApplyToSpecificProducts,
			ProductIDs:   []int64{999}, // Không có trong cart
		}
		mockCart := &cart.CartView{Items: []cart.CartItemView{{ProductID: 1}, {ProductID: 2}}} // Giỏ hàng không có SP 999

		mockCartUC.On("GetCartView", ctx, userID).Return(mockCart, nil).Once()
		mockRepo.On("GetByCode", ctx, "SPECIFIC").Return(mockVoucher, nil).Once()
		mockRepo.On("HasUserUsedVoucher", ctx, userID, mockVoucher.ID).Return(false, nil).Once()
		mockRepo.On("GetProductCategories", ctx, mock.Anything).Return(map[int64][]int64{}, nil).Once()

		_, err := usecase.ApplyToCart(ctx, userID, "SPECIFIC")

		assert.Error(t, err)
		assert.Equal(t, voucher.ErrNoApplicableProducts, err)
	})
}
