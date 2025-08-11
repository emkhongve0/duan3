package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/internal/product"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks cho các Repository (Đã hoàn thiện 100% theo Interface) ---

// --- mockCartRepository ---
type mockCartRepository struct{ mock.Mock }

func (m *mockCartRepository) Create(userID int64) (*cart.Cart, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*cart.Cart), args.Error(1)
}
func (m *mockCartRepository) GetByUserID(userID int64) (*cart.Cart, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*cart.Cart), args.Error(1)
}
func (m *mockCartRepository) GetItemByCartAndVariant(cartID, variantID int64) (*cart.CartItem, error) {
	args := m.Called(cartID, variantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*cart.CartItem), args.Error(1)
}
func (m *mockCartRepository) AddItem(item *cart.CartItem) error {
	return m.Called(item).Error(0)
}
func (m *mockCartRepository) GetItemByID(cartItemID int64) (*cart.CartItem, error) {
	args := m.Called(cartItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*cart.CartItem), args.Error(1)
}
func (m *mockCartRepository) UpdateItemQuantityByID(cartItemID int64, quantity int) error {
	return m.Called(cartItemID, quantity).Error(0)
}
func (m *mockCartRepository) RemoveItem(userID, cartItemID int64) error {
	return m.Called(userID, cartItemID).Error(0)
}
func (m *mockCartRepository) ClearCart(cartID int64) error {
	return m.Called(cartID).Error(0)
}

// --- mockProductRepository ---
type mockProductRepository struct{ mock.Mock }

func (m *mockProductRepository) Create(p *product.Product) error { return m.Called(p).Error(0) }
func (m *mockProductRepository) GetByID(id int64) (*product.Product, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.Product), args.Error(1)
}
func (m *mockProductRepository) GetAll(limit, offset int) ([]product.Product, error) {
	return nil, nil
}
func (m *mockProductRepository) Update(p *product.Product) error { return nil }
func (m *mockProductRepository) Delete(id int64) error           { return m.Called(id).Error(0) }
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
func (m *mockProductRepository) GetVariantByID(ctx context.Context, variantID int64) (*product.ProductVariant, error) {
	args := m.Called(ctx, variantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.ProductVariant), args.Error(1)
}

// --- mockFlashSaleRepository ---
type mockFlashSaleRepository struct{ mock.Mock }

func (m *mockFlashSaleRepository) Create(ctx context.Context, fs *flashsale.FlashSale) error {
	return m.Called(ctx, fs).Error(0)
}
func (m *mockFlashSaleRepository) AddProduct(ctx context.Context, fsp *flashsale.FlashSaleProduct) error {
	return m.Called(ctx, fsp).Error(0)
}
func (m *mockFlashSaleRepository) GetByID(ctx context.Context, id int64) (*flashsale.FlashSale, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flashsale.FlashSale), args.Error(1)
}
func (m *mockFlashSaleRepository) GetProductByVariant(ctx context.Context, fsID, variantID int64) (*flashsale.FlashSaleProduct, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetActive(ctx context.Context, now time.Time) ([]flashsale.FlashSale, error) {
	args := m.Called(ctx, now)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]flashsale.FlashSale), args.Error(1)
}
func (m *mockFlashSaleRepository) GetProductsBySaleID(ctx context.Context, id int64) ([]flashsale.FlashSaleProduct, error) {
	return nil, nil
}
func (m *mockFlashSaleRepository) GetActiveSaleForVariant(ctx context.Context, variantID int64, now time.Time) (*flashsale.FlashSaleProduct, error) {
	args := m.Called(ctx, variantID, now)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flashsale.FlashSaleProduct), args.Error(1)
}
func (m *mockFlashSaleRepository) GetFlashSaleProductByID(ctx context.Context, id int64) (*flashsale.FlashSaleProduct, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flashsale.FlashSaleProduct), args.Error(1)
}
func (m *mockFlashSaleRepository) IncrementSoldCount(tx *sql.Tx, id int64, quantity int) error {
	return nil
}

// --- Hàm tiện ích để setup ---
func setupCartUsecaseTest() (cart.Usecase, *mockCartRepository, *mockProductRepository, *mockFlashSaleRepository) {
	mockCartRepo := new(mockCartRepository)
	mockProductRepo := new(mockProductRepository)
	mockFsRepo := new(mockFlashSaleRepository)
	usecase := NewCartUsecase(mockCartRepo, mockProductRepo, mockFsRepo)
	return usecase, mockCartRepo, mockProductRepo, mockFsRepo
}

// --- Test Cases ---

func TestCartUsecase_AddToCart(t *testing.T) {
	uc, mockCartRepo, mockProductRepo, mockFsRepo := setupCartUsecaseTest()
	ctx := context.Background()
	userID := int64(1)
	mockCart := &cart.Cart{ID: 100, UserID: userID}
	mockVariant := &product.ProductVariant{ID: 1, SalePrice: 100}

	t.Run("Thành công - Thêm sản phẩm mới (không sale)", func(t *testing.T) {
		req := cart.AddToCartRequest{ProductVariantID: 1, Quantity: 2}

		mockCartRepo.On("GetByUserID", userID).Return(mockCart, nil).Once()
		mockProductRepo.On("GetVariantByID", ctx, req.ProductVariantID).Return(mockVariant, nil).Once()
		mockFsRepo.On("GetActiveSaleForVariant", ctx, req.ProductVariantID, mock.AnythingOfType("time.Time")).Return(nil, sql.ErrNoRows).Once()
		mockCartRepo.On("GetItemByCartAndVariant", mockCart.ID, req.ProductVariantID).Return(nil, sql.ErrNoRows).Once()
		mockCartRepo.On("AddItem", mock.AnythingOfType("*cart.CartItem")).Return(nil).Once()

		err := uc.AddToCart(ctx, userID, req)
		assert.NoError(t, err)
		mockCartRepo.AssertExpectations(t)
		mockProductRepo.AssertExpectations(t)
		mockFsRepo.AssertExpectations(t)
	})

	t.Run("Thành công - Cập nhật số lượng sản phẩm đã có", func(t *testing.T) {
		req := cart.AddToCartRequest{ProductVariantID: 1, Quantity: 1}
		existingItem := &cart.CartItem{ID: 99, CartID: mockCart.ID, ProductVariantID: 1, Quantity: 2}
		newQuantity := existingItem.Quantity + req.Quantity

		mockCartRepo.On("GetByUserID", userID).Return(mockCart, nil).Once()
		mockProductRepo.On("GetVariantByID", ctx, req.ProductVariantID).Return(mockVariant, nil).Once()
		mockFsRepo.On("GetActiveSaleForVariant", ctx, req.ProductVariantID, mock.AnythingOfType("time.Time")).Return(nil, sql.ErrNoRows).Once()
		mockCartRepo.On("GetItemByCartAndVariant", mockCart.ID, req.ProductVariantID).Return(existingItem, nil).Once()
		mockCartRepo.On("UpdateItemQuantityByID", existingItem.ID, newQuantity).Return(nil).Once()

		err := uc.AddToCart(ctx, userID, req)
		assert.NoError(t, err)
		mockCartRepo.AssertExpectations(t)
	})

	t.Run("Thành công - Thêm sản phẩm flash sale", func(t *testing.T) {
		req := cart.AddToCartRequest{ProductVariantID: 2, Quantity: 1}
		mockFlashSaleProduct := &flashsale.FlashSaleProduct{ID: 50, Quantity: 10, SoldQuantity: 2} // Còn 8 sản phẩm

		mockCartRepo.On("GetByUserID", userID).Return(mockCart, nil).Once()
		mockProductRepo.On("GetVariantByID", ctx, req.ProductVariantID).Return(&product.ProductVariant{ID: 2}, nil).Once()
		mockFsRepo.On("GetActiveSaleForVariant", ctx, req.ProductVariantID, mock.AnythingOfType("time.Time")).Return(mockFlashSaleProduct, nil).Once()
		mockCartRepo.On("GetItemByCartAndVariant", mockCart.ID, req.ProductVariantID).Return(nil, sql.ErrNoRows).Once()
		mockCartRepo.On("AddItem", mock.AnythingOfType("*cart.CartItem")).Return(nil).Once()

		err := uc.AddToCart(ctx, userID, req)
		assert.NoError(t, err)
		mockCartRepo.AssertExpectations(t)
	})

	t.Run("Thất bại - Hết hàng flash sale", func(t *testing.T) {
		req := cart.AddToCartRequest{ProductVariantID: 3, Quantity: 5}
		mockFlashSaleProduct := &flashsale.FlashSaleProduct{ID: 51, Quantity: 10, SoldQuantity: 8} // Còn 2 sản phẩm

		mockCartRepo.On("GetByUserID", userID).Return(mockCart, nil).Once()
		mockProductRepo.On("GetVariantByID", ctx, req.ProductVariantID).Return(&product.ProductVariant{ID: 3}, nil).Once()
		mockFsRepo.On("GetActiveSaleForVariant", ctx, req.ProductVariantID, mock.AnythingOfType("time.Time")).Return(mockFlashSaleProduct, nil).Once()

		err := uc.AddToCart(ctx, userID, req)
		assert.Error(t, err)
		assert.Equal(t, cart.ErrOutOfStock, err)
		mockCartRepo.AssertExpectations(t)
	})
}

func TestCartUsecase_GetCartView(t *testing.T) {
	uc, mockCartRepo, mockProductRepo, mockFsRepo := setupCartUsecaseTest()
	ctx := context.Background()
	userID := int64(1)
	variantID := int64(1)
	fsProductID := int64(50)

	t.Run("Thành công - Lấy giỏ hàng có cả sản phẩm thường và sale", func(t *testing.T) {
		mockCartWithItems := &cart.Cart{
			ID:     100,
			UserID: userID,
			Items: []cart.CartItem{
				{ID: 99, ProductVariantID: variantID, Quantity: 2, FlashSaleProductID: &fsProductID},
			},
		}
		mockVariant := &product.ProductVariant{ID: variantID, ProductID: 10, OriginalPrice: 120, SalePrice: 100}
		mockProduct := &product.Product{ID: 10, Name: "Sản phẩm Test"}
		mockFlashSale := &flashsale.FlashSale{StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour)}
		mockFlashSaleProduct := &flashsale.FlashSaleProduct{ID: fsProductID, FlashSaleID: 1, SalePrice: 80}

		mockCartRepo.On("GetByUserID", userID).Return(mockCartWithItems, nil).Once()
		mockProductRepo.On("GetVariantByID", ctx, variantID).Return(mockVariant, nil).Times(2)
		mockProductRepo.On("GetByID", mockVariant.ProductID).Return(mockProduct, nil).Once()
		mockFsRepo.On("GetFlashSaleProductByID", ctx, fsProductID).Return(mockFlashSaleProduct, nil).Once()
		mockFsRepo.On("GetByID", ctx, mockFlashSaleProduct.FlashSaleID).Return(mockFlashSale, nil).Once()

		view, err := uc.GetCartView(ctx, userID)

		assert.NoError(t, err)
		assert.NotNil(t, view)
		assert.Len(t, view.Items, 1)
		assert.Equal(t, float64(80), view.Items[0].Price)     // Lấy giá flash sale
		assert.Equal(t, float64(160), view.Items[0].Subtotal) // 80 * 2
		assert.Equal(t, float64(160), view.TotalAmount)
		mockCartRepo.AssertExpectations(t)
	})

	t.Run("Thất bại - Không tìm thấy giỏ hàng", func(t *testing.T) {
		mockCartRepo.On("GetByUserID", userID).Return(nil, sql.ErrNoRows).Once()
		_, err := uc.GetCartView(ctx, userID)
		assert.Error(t, err)
		assert.Equal(t, cart.ErrCartNotFound, err)
		mockCartRepo.AssertExpectations(t)
	})
}

func TestCartUsecase_UpdateItemQuantity(t *testing.T) {
	uc, mockCartRepo, _, _ := setupCartUsecaseTest()
	ctx := context.Background()
	userID := int64(1)
	cartItemID := int64(99)
	mockUserCart := &cart.Cart{ID: 100, UserID: userID}

	t.Run("Thành công - Cập nhật số lượng", func(t *testing.T) {
		itemInCart := &cart.CartItem{ID: cartItemID, CartID: mockUserCart.ID}
		newQuantity := 5

		mockCartRepo.On("GetByUserID", userID).Return(mockUserCart, nil).Once()
		mockCartRepo.On("GetItemByID", cartItemID).Return(itemInCart, nil).Once()
		mockCartRepo.On("UpdateItemQuantityByID", cartItemID, newQuantity).Return(nil).Once()

		err := uc.UpdateItemQuantity(ctx, userID, cartItemID, newQuantity)
		assert.NoError(t, err)
		mockCartRepo.AssertExpectations(t)
	})

	t.Run("Thất bại - Không có quyền cập nhật", func(t *testing.T) {
		itemInAnotherCart := &cart.CartItem{ID: cartItemID, CartID: 999}
		newQuantity := 5

		mockCartRepo.On("GetByUserID", userID).Return(mockUserCart, nil).Once()
		mockCartRepo.On("GetItemByID", cartItemID).Return(itemInAnotherCart, nil).Once()

		err := uc.UpdateItemQuantity(ctx, userID, cartItemID, newQuantity)
		assert.Error(t, err)
		assert.Equal(t, cart.ErrForbidden, err)
		mockCartRepo.AssertExpectations(t)
	})
}

func TestCartUsecase_RemoveItem(t *testing.T) {
	uc, mockCartRepo, _, _ := setupCartUsecaseTest()
	ctx := context.Background()
	userID := int64(1)
	cartItemID := int64(99)

	t.Run("Thành công - Xóa sản phẩm", func(t *testing.T) {
		mockCartRepo.On("RemoveItem", userID, cartItemID).Return(nil).Once()
		err := uc.RemoveItem(ctx, userID, cartItemID)
		assert.NoError(t, err)
		mockCartRepo.AssertExpectations(t)
	})

	t.Run("Thất bại - Sản phẩm không tồn tại hoặc không thuộc sở hữu", func(t *testing.T) {
		mockCartRepo.On("RemoveItem", userID, cartItemID).Return(cart.ErrCartItemNotFound).Once()
		err := uc.RemoveItem(ctx, userID, cartItemID)
		assert.Error(t, err)
		assert.Equal(t, cart.ErrCartItemNotFound, err)
		mockCartRepo.AssertExpectations(t)
	})
}
