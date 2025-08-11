package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/internal/order"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/internal/voucher"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks cho các Interfaces ---
// Lưu ý: Các mock này được giữ nguyên để tương thích với các test khác có thể được thêm vào sau này.
// Tuy nhiên, trong TestOrderUsecase_CreateOrderFromCart, chúng ta sẽ chỉ sử dụng những mock cần thiết.

type mockOrderRepository struct{ mock.Mock }

func (m *mockOrderRepository) Create(o *order.Order, v *voucher.Voucher) error {
	return m.Called(o, v).Error(0)
}
func (m *mockOrderRepository) CreateReturnRequest(ctx context.Context, returnReq *order.ReturnRequest) error {
	return m.Called(ctx, returnReq).Error(0)
}
func (m *mockOrderRepository) GetByUserID(ctx context.Context, userID int64, filter order.ListUserOrdersFilter) ([]order.Order, error) {
	args := m.Called(ctx, userID, filter)
	return args.Get(0).([]order.Order), args.Error(1)
}
func (m *mockOrderRepository) GetByCodeAndEmail(ctx context.Context, code string, email string) (*order.Order, error) {
	args := m.Called(ctx, code, email)
	return args.Get(0).(*order.Order), args.Error(1)
}
func (m *mockOrderRepository) BeginTx(ctx context.Context) (*sql.Tx, error) { return nil, nil }
func (m *mockOrderRepository) Commit(tx *sql.Tx) error                      { return nil }
func (m *mockOrderRepository) Rollback(tx *sql.Tx) error                    { return nil }
func (m *mockOrderRepository) GetByID(ctx context.Context, id int64) (*order.Order, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order.Order), args.Error(1)
}
func (m *mockOrderRepository) GetStatusHistory(ctx context.Context, orderID int64) ([]order.OrderStatusHistory, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]order.OrderStatusHistory), args.Error(1)
}
func (m *mockOrderRepository) UpdateStatus(ctx context.Context, orderID int64, status string, note *string) error {
	return m.Called(ctx, orderID, status, note).Error(0)
}

type mockProductRepository struct{ mock.Mock }

func (m *mockProductRepository) GetVariantByID(ctx context.Context, variantID int64) (*product.ProductVariant, error) {
	args := m.Called(ctx, variantID)
	return args.Get(0).(*product.ProductVariant), args.Error(1)
}
func (m *mockProductRepository) DecrementStock(tx *sql.Tx, variantID int64, quantity int) error {
	return nil
}
func (m *mockProductRepository) Create(p *product.Product) error                     { return nil }
func (m *mockProductRepository) GetByID(id int64) (*product.Product, error)          { return nil, nil }
func (m *mockProductRepository) GetAll(limit, offset int) ([]product.Product, error) { return nil, nil }
func (m *mockProductRepository) Update(p *product.Product) error                     { return nil }
func (m *mockProductRepository) Delete(id int64) error                               { return nil }
func (m *mockProductRepository) GetSuggestedProducts(productID int64, limit int) ([]product.Product, error) {
	return nil, nil
}
func (m *mockProductRepository) RecordProductView(ctx context.Context, userID, productID int64) error {
	return nil
}
func (m *mockProductRepository) Search(ctx context.Context, query string, filters product.SearchFilters) ([]product.Product, error) {
	return nil, nil
}
func (m *mockProductRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	return nil, nil
}

type mockFlashSaleRepository struct{ mock.Mock }

func (m *mockFlashSaleRepository) Create(ctx context.Context, fs *flashsale.FlashSale) error {
	return nil
}
func (m *mockFlashSaleRepository) AddProduct(ctx context.Context, fsp *flashsale.FlashSaleProduct) error {
	return nil
}
func (m *mockFlashSaleRepository) GetByID(ctx context.Context, id int64) (*flashsale.FlashSale, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetProductByVariant(ctx context.Context, fsID, variantID int64) (*flashsale.FlashSaleProduct, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetActive(ctx context.Context, now time.Time) ([]flashsale.FlashSale, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetProductsBySaleID(ctx context.Context, id int64) ([]flashsale.FlashSaleProduct, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetActiveSaleForVariant(ctx context.Context, variantID int64, now time.Time) (*flashsale.FlashSaleProduct, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetFlashSaleProductByID(ctx context.Context, id int64) (*flashsale.FlashSaleProduct, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) IncrementSoldCount(tx *sql.Tx, id int64, quantity int) error {
	return nil
}

type mockCartUsecase struct{ mock.Mock }

func (m *mockCartUsecase) GetCartView(ctx context.Context, userID int64) (*cart.CartView, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*cart.CartView), args.Error(1)
}
func (m *mockCartUsecase) AddToCart(ctx context.Context, userID int64, req cart.AddToCartRequest) error {
	return nil
}
func (m *mockCartUsecase) RemoveItem(ctx context.Context, userID int64, variantID int64) error {
	return nil
}
func (m *mockCartUsecase) UpdateItemQuantity(ctx context.Context, userID int64, variantID int64, quantity int) error {
	return nil
}

type mockVoucherUsecase struct{ mock.Mock }

func (m *mockVoucherUsecase) ApplyToCart(ctx context.Context, userID int64, voucherCode string) (*voucher.ApplyVoucherResponse, error) {
	args := m.Called(ctx, userID, voucherCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.ApplyVoucherResponse), args.Error(1)
}
func (m *mockVoucherUsecase) GetByCode(ctx context.Context, code string) (*voucher.Voucher, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.Voucher), args.Error(1)
}
func (m *mockVoucherUsecase) BulkCreate(ctx context.Context, req voucher.BulkCreateVoucherRequest) (*voucher.BulkCreateVoucherResponse, error) {
	return nil, nil
}
func (m *mockVoucherUsecase) Create(ctx context.Context, req voucher.CreateVoucherRequest) (*voucher.Voucher, error) {
	return nil, nil
}
func (m *mockVoucherUsecase) Delete(ctx context.Context, voucherID int64) error { return nil }
func (m *mockVoucherUsecase) ListAvailableForUser(ctx context.Context, userID int64) ([]voucher.VoucherPublicView, error) {
	return nil, nil
}
func (m *mockVoucherUsecase) Update(ctx context.Context, voucherID int64, req voucher.UpdateVoucherRequest) (*voucher.Voucher, error) {
	return nil, nil
}
func (m *mockVoucherUsecase) UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error {
	return nil
}

type mockOtpUsecase struct{ mock.Mock }

func (m *mockOtpUsecase) GenerateAndSend(ctx context.Context, context, subject, recipient string) error {
	return nil
}
func (m *mockOtpUsecase) Verify(ctx context.Context, context, subject, code string) (bool, error) {
	return false, nil
}

// --- Test Cases ---

func TestOrderUsecase_CreateOrderFromCart(t *testing.T) {
	// --- Dữ liệu dùng chung cho các test case ---
	userID := int64(1)
	ctx := context.Background()
	shippingAddress := "123 Test St, Go Vap, HCMC"
	mockCartView := &cart.CartView{
		Items: []cart.CartItemView{
			{ProductVariantID: 1, Quantity: 2, Price: 10.0}, // 2 * 10 = 20
			{ProductVariantID: 2, Quantity: 1, Price: 25.0}, // 1 * 25 = 25
		},
		TotalAmount: 45.0, // Tổng tiền gốc
	}

	// --- Test case 1: Tạo đơn hàng thành công (không có voucher) ---
	t.Run("Tạo đơn hàng thành công không có voucher", func(t *testing.T) {
		// Arrange: Khởi tạo mock cho riêng test case này
		mockOrderRepo := new(mockOrderRepository)
		mockCartUc := new(mockCartUsecase)
		// Các mock khác không cần thiết cho test case này nhưng vẫn phải khởi tạo để NewOrderUsecase không bị lỗi
		mockProductRepo := new(mockProductRepository)
		mockFsRepo := new(mockFlashSaleRepository)
		mockVoucherUc := new(mockVoucherUsecase)
		mockOtpUc := new(mockOtpUsecase)

		usecase := NewOrderUsecase(mockOrderRepo, mockCartUc, mockProductRepo, mockFsRepo, mockVoucherUc, mockOtpUc)
		req := order.CreateOrderRequest{ShippingAddress: shippingAddress} // Không có voucher code

		// Thiết lập kỳ vọng cho các mock
		mockCartUc.On("GetCartView", ctx, userID).Return(mockCartView, nil).Once()

		// Kỳ vọng hàm Create sẽ được gọi.
		// Dùng mock.Run để kiểm tra các giá trị được truyền vào
		mockOrderRepo.On("Create", mock.AnythingOfType("*order.Order"), (*voucher.Voucher)(nil)).
			Run(func(args mock.Arguments) {
				createdOrder := args.Get(0).(*order.Order)
				assert.Equal(t, userID, createdOrder.UserID)
				assert.Equal(t, shippingAddress, createdOrder.ShippingAddress)
				assert.Equal(t, mockCartView.TotalAmount, createdOrder.SubTotal)
				assert.Equal(t, 0.0, createdOrder.DiscountAmount) // Không có giảm giá
				assert.Equal(t, mockCartView.TotalAmount, createdOrder.TotalAmount)
				assert.Equal(t, order.StatusPendingConfirmation, createdOrder.Status)
				assert.Len(t, createdOrder.Items, 2)
				assert.False(t, createdOrder.AppliedVoucherCode.Valid) // Không có voucher
			}).
			Return(nil).Once()

		// Act: Gọi hàm cần test
		newOrder, err := usecase.CreateOrderFromCart(ctx, userID, req)

		// Assert: Kiểm tra kết quả
		assert.NoError(t, err)
		assert.NotNil(t, newOrder)
		assert.Equal(t, mockCartView.TotalAmount, newOrder.TotalAmount) // Tổng tiền cuối cùng bằng tổng tiền giỏ hàng
		mockCartUc.AssertExpectations(t)
		mockOrderRepo.AssertExpectations(t)
	})

	// --- Test case 2: Thất bại do giỏ hàng trống ---
	t.Run("Thất bại do giỏ hàng trống", func(t *testing.T) {
		// Arrange
		mockOrderRepo := new(mockOrderRepository)
		mockCartUc := new(mockCartUsecase)
		mockProductRepo := new(mockProductRepository)
		mockFsRepo := new(mockFlashSaleRepository)
		mockVoucherUc := new(mockVoucherUsecase)
		mockOtpUc := new(mockOtpUsecase)
		usecase := NewOrderUsecase(mockOrderRepo, mockCartUc, mockProductRepo, mockFsRepo, mockVoucherUc, mockOtpUc)
		req := order.CreateOrderRequest{ShippingAddress: shippingAddress}
		emptyCart := &cart.CartView{Items: []cart.CartItemView{}}

		mockCartUc.On("GetCartView", ctx, userID).Return(emptyCart, nil).Once()

		// Act
		newOrder, err := usecase.CreateOrderFromCart(ctx, userID, req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, newOrder)
		assert.Equal(t, order.ErrCartIsEmpty, err)
		mockCartUc.AssertExpectations(t)
		// Đảm bảo hàm Create không bao giờ được gọi
		mockOrderRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	// --- Test case 3: Tạo đơn hàng thành công VỚI VOUCHER hợp lệ ---
	t.Run("Tạo đơn hàng thành công với voucher hợp lệ", func(t *testing.T) {
		// Arrange
		mockOrderRepo := new(mockOrderRepository)
		mockCartUc := new(mockCartUsecase)
		mockVoucherUc := new(mockVoucherUsecase)
		mockProductRepo := new(mockProductRepository)
		mockFsRepo := new(mockFlashSaleRepository)
		mockOtpUc := new(mockOtpUsecase)
		usecase := NewOrderUsecase(mockOrderRepo, mockCartUc, mockProductRepo, mockFsRepo, mockVoucherUc, mockOtpUc)

		voucherCode := "GIAM10"
		req := order.CreateOrderRequest{
			ShippingAddress: shippingAddress,
			VoucherCode:     &voucherCode,
		}

		// Giảm giá 10, tổng cuối cùng là 35
		mockApplyResponse := &voucher.ApplyVoucherResponse{Discount: 10.0, FinalTotal: 35.0}
		mockVoucherDetails := &voucher.Voucher{ID: 99, Code: voucherCode}

		mockCartUc.On("GetCartView", ctx, userID).Return(mockCartView, nil).Once()
		mockVoucherUc.On("ApplyToCart", ctx, userID, voucherCode).Return(mockApplyResponse, nil).Once()
		mockVoucherUc.On("GetByCode", ctx, voucherCode).Return(mockVoucherDetails, nil).Once()

		mockOrderRepo.On("Create", mock.AnythingOfType("*order.Order"), mockVoucherDetails).
			Run(func(args mock.Arguments) {
				createdOrder := args.Get(0).(*order.Order)
				assert.Equal(t, mockCartView.TotalAmount, createdOrder.SubTotal)
				assert.Equal(t, mockApplyResponse.Discount, createdOrder.DiscountAmount)
				assert.Equal(t, mockApplyResponse.FinalTotal, createdOrder.TotalAmount)
				assert.True(t, createdOrder.AppliedVoucherCode.Valid)
				assert.Equal(t, voucherCode, createdOrder.AppliedVoucherCode.String)
			}).
			Return(nil).Once()

		// Act
		newOrder, err := usecase.CreateOrderFromCart(ctx, userID, req)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, newOrder)
		assert.Equal(t, mockApplyResponse.FinalTotal, newOrder.TotalAmount)
		mockCartUc.AssertExpectations(t)
		mockVoucherUc.AssertExpectations(t)
		mockOrderRepo.AssertExpectations(t)
	})

	// --- Test case 4: Thất bại do áp dụng voucher không hợp lệ ---
	t.Run("Thất bại do áp dụng voucher không hợp lệ", func(t *testing.T) {
		// Arrange
		mockOrderRepo := new(mockOrderRepository)
		mockCartUc := new(mockCartUsecase)
		mockVoucherUc := new(mockVoucherUsecase)
		mockProductRepo := new(mockProductRepository)
		mockFsRepo := new(mockFlashSaleRepository)
		mockOtpUc := new(mockOtpUsecase)
		usecase := NewOrderUsecase(mockOrderRepo, mockCartUc, mockProductRepo, mockFsRepo, mockVoucherUc, mockOtpUc)

		voucherCode := "VOUCHERXIN"
		req := order.CreateOrderRequest{
			ShippingAddress: shippingAddress,
			VoucherCode:     &voucherCode,
		}
		expectedErr := errors.New("voucher không hợp lệ")

		mockCartUc.On("GetCartView", ctx, userID).Return(mockCartView, nil).Once()
		// Mock hàm ApplyToCart trả về lỗi
		mockVoucherUc.On("ApplyToCart", ctx, userID, voucherCode).Return(nil, expectedErr).Once()

		// Act
		newOrder, err := usecase.CreateOrderFromCart(ctx, userID, req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, newOrder)
		assert.Equal(t, expectedErr, err)
		mockCartUc.AssertExpectations(t)
		mockVoucherUc.AssertExpectations(t)
		mockOrderRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})
}
