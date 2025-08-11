package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/internal/product"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks cho các Repository (Đã hoàn thiện 100% theo Interface) ---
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
	args := m.Called(ctx, fsID, variantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flashsale.FlashSaleProduct), args.Error(1)
}
func (m *mockFlashSaleRepository) GetActive(ctx context.Context, now time.Time) ([]flashsale.FlashSale, error) {
	args := m.Called(ctx, now)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]flashsale.FlashSale), args.Error(1)
}
func (m *mockFlashSaleRepository) GetProductsBySaleID(ctx context.Context, id int64) ([]flashsale.FlashSaleProduct, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]flashsale.FlashSaleProduct), args.Error(1)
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

type mockProductRepository struct{ mock.Mock }

func (m *mockProductRepository) GetVariantByID(ctx context.Context, variantID int64) (*product.ProductVariant, error) {
	args := m.Called(ctx, variantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.ProductVariant), args.Error(1)
}
func (m *mockProductRepository) GetByID(id int64) (*product.Product, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.Product), args.Error(1)
}

// ... (triển khai đầy đủ các mock của product repository)
func (m *mockProductRepository) Create(p *product.Product) error                     { return nil }
func (m *mockProductRepository) GetAll(limit, offset int) ([]product.Product, error) { return nil, nil }
func (m *mockProductRepository) Update(p *product.Product) error                     { return nil }
func (m *mockProductRepository) Delete(id int64) error                               { return nil }
func (m *mockProductRepository) GetSuggestedProducts(productID int64, limit int) ([]product.Product, error) {
	return nil, nil
}
func (m *mockProductRepository) RecordProductView(ctx context.Context, userID, productID int64) error {
	return m.Called(ctx, userID, productID).Error(0)
}
func (m *mockProductRepository) Search(ctx context.Context, query string, filters product.SearchFilters) ([]product.Product, error) {
	return nil, nil
}
func (m *mockProductRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	return nil, nil
}
func (m *mockProductRepository) DecrementStock(tx *sql.Tx, variantID int64, quantity int) error {
	return nil
}

// --- Test Cases ---

func TestFlashSaleUsecase_AddProduct(t *testing.T) {
	mockFsRepo := new(mockFlashSaleRepository)
	mockProductRepo := new(mockProductRepository)
	usecase := NewFlashSaleUsecase(mockFsRepo, mockProductRepo)

	ctx := context.Background()
	fsID := int64(1)
	req := flashsale.AddProductRequest{ProductVariantID: 10, SalePrice: 99, Quantity: 10}

	t.Run("Thêm sản phẩm vào sale thành công", func(t *testing.T) {
		// Arrange
		mockFsRepo.On("GetByID", ctx, fsID).Return(&flashsale.FlashSale{ID: fsID}, nil).Once()
		mockFsRepo.On("GetProductByVariant", ctx, fsID, req.ProductVariantID).Return(nil, nil).Once() // Giả lập chưa tồn tại
		mockFsRepo.On("AddProduct", ctx, mock.AnythingOfType("*flashsale.FlashSaleProduct")).Return(nil).Once()

		// Act
		fsp, err := usecase.AddProduct(ctx, fsID, req)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, fsp)
		mockFsRepo.AssertExpectations(t)
	})

	t.Run("Thất bại do sản phẩm đã có trong sale", func(t *testing.T) {
		// Arrange
		mockFsRepo.On("GetByID", ctx, fsID).Return(&flashsale.FlashSale{ID: fsID}, nil).Once()
		mockFsRepo.On("GetProductByVariant", ctx, fsID, req.ProductVariantID).Return(&flashsale.FlashSaleProduct{}, nil).Once() // Giả lập đã tồn tại

		// Act
		_, err := usecase.AddProduct(ctx, fsID, req)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, flashsale.ErrProductInSale, err)
		mockFsRepo.AssertExpectations(t)
	})
}

func TestFlashSaleUsecase_GetActive(t *testing.T) {
	mockFsRepo := new(mockFlashSaleRepository)
	mockProductRepo := new(mockProductRepository)
	usecase := NewFlashSaleUsecase(mockFsRepo, mockProductRepo)
	ctx := context.Background()

	t.Run("Lấy danh sách sale đang hoạt động thành công", func(t *testing.T) {
		mockSales := []flashsale.FlashSale{{ID: 1, Name: "Big Sale"}}
		mockProductsInSale := []flashsale.FlashSaleProduct{{ID: 101, ProductVariantID: 201}}
		mockVariant := &product.ProductVariant{ID: 201, ProductID: 301, SKU: "SKU123", OriginalPrice: 200}
		mockProduct := &product.Product{ID: 301, Name: "Test Product"}

		mockFsRepo.On("GetActive", ctx, mock.AnythingOfType("time.Time")).Return(mockSales, nil).Once()
		mockFsRepo.On("GetProductsBySaleID", ctx, mockSales[0].ID).Return(mockProductsInSale, nil).Once()
		mockProductRepo.On("GetVariantByID", ctx, mockProductsInSale[0].ProductVariantID).Return(mockVariant, nil).Once()
		mockProductRepo.On("GetByID", mockVariant.ProductID).Return(mockProduct, nil).Once()

		saleViews, err := usecase.GetActive(ctx)

		assert.NoError(t, err)
		assert.Len(t, saleViews, 1)
	})
}
