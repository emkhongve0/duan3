package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/product"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock ProductRepository (Đã hoàn thiện 100% theo Interface) ---
type mockProductRepository struct {
	mock.Mock
}

func (m *mockProductRepository) Create(p *product.Product) error {
	return m.Called(p).Error(0)
}
func (m *mockProductRepository) GetByID(id int64) (*product.Product, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.Product), args.Error(1)
}
func (m *mockProductRepository) GetAll(limit, offset int) ([]product.Product, error) { return nil, nil }
func (m *mockProductRepository) Update(p *product.Product) error                     { return nil }
func (m *mockProductRepository) Delete(id int64) error                               { return nil }

// === PHẦN SỬA LỖI: Bỏ context.Context khỏi chữ ký mock ===
func (m *mockProductRepository) GetSuggestedProducts(productID int64, limit int) ([]product.Product, error) {
	args := m.Called(productID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}
func (m *mockProductRepository) RecordProductView(ctx context.Context, userID, productID int64) error {
	return m.Called(ctx, userID, productID).Error(0)
}
func (m *mockProductRepository) Search(ctx context.Context, query string, filters product.SearchFilters) ([]product.Product, error) {
	args := m.Called(ctx, query, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}
func (m *mockProductRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}
func (m *mockProductRepository) GetVariantByID(ctx context.Context, variantID int64) (*product.ProductVariant, error) {
	args := m.Called(ctx, variantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.ProductVariant), args.Error(1)
}
func (m *mockProductRepository) DecrementStock(tx *sql.Tx, variantID int64, quantity int) error {
	return nil
}

// --- Test Cases cho ProductUsecase (Giữ nguyên) ---

func TestProductUsecase_CreateProduct(t *testing.T) {
	mockRepo := new(mockProductRepository)
	usecase := NewProductUsecase(mockRepo)
	req := product.CreateProductRequest{Name: "Áo Hoodie"}
	mockRepo.On("Create", mock.AnythingOfType("*product.Product")).Return(nil).Once()
	_, err := usecase.CreateProduct(req)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
func TestProductUsecase_GetSuggestedProducts(t *testing.T) {
	mockRepo := new(mockProductRepository)
	usecase := NewProductUsecase(mockRepo)
	productID := int64(1)

	mockSuggestedProducts := []product.Product{{ID: 10, Name: "Suggested Product 1"}}

	// === PHẦN SỬA LỖI: Bỏ context khỏi lời gọi mock.On ===
	// Mong đợi mock được gọi với 2 tham số: (productID, limit)
	mockRepo.On("GetSuggestedProducts", productID, 8).Return(mockSuggestedProducts, nil).Once()

	// === PHẦN SỬA LỖI: Bỏ context khỏi lời gọi usecase ===
	products, err := usecase.GetSuggestedProducts(productID)

	assert.NoError(t, err)
	assert.Len(t, products, 1)
	mockRepo.AssertExpectations(t)
}

func TestProductUsecase_RecordProductView(t *testing.T) {
	mockRepo := new(mockProductRepository)
	usecase := NewProductUsecase(mockRepo)
	userID, productID := int64(1), int64(10)
	ctx := context.Background() // Thêm context

	// === PHẦN SỬA LỖI: Mong đợi mock được gọi với 3 tham số ===
	mockRepo.On("RecordProductView", ctx, userID, productID).Return(nil).Once()

	// === PHẦN SỬA LỖI: Truyền context vào lời gọi usecase ===
	err := usecase.RecordProductView(ctx, userID, productID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// === PHẦN THÊM MỚI: Test Cases cho SearchUsecase ===

func TestSearchUsecase_SearchProducts(t *testing.T) {
	mockRepo := new(mockProductRepository)
	usecase := NewSearchUsecase(mockRepo)
	ctx := context.Background()

	t.Run("Tìm kiếm với query và bộ lọc category", func(t *testing.T) {
		// Arrange
		query := "áo"
		categoryID := int64(1)
		filters := product.SearchFilters{
			Page:       1,
			Limit:      10,
			CategoryID: &categoryID,
		}

		mockProducts := []product.Product{{ID: 1, Name: "Áo Thun"}}
		mockRepo.On("Search", ctx, query, filters).Return(mockProducts, nil).Once()

		// Act
		results, err := usecase.SearchProducts(ctx, query, filters)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, results)
		assert.Len(t, results, 1)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Tìm kiếm chỉ với bộ lọc giá và sắp xếp", func(t *testing.T) {
		// Arrange
		minPrice := 100000.0
		maxPrice := 500000.0
		filters := product.SearchFilters{
			Page:     1,
			Limit:    12,
			MinPrice: &minPrice,
			MaxPrice: &maxPrice,
			SortBy:   "price_asc",
		}

		mockProducts := []product.Product{{ID: 2, Name: "Quần Jeans"}}
		// Tìm kiếm với query rỗng
		mockRepo.On("Search", ctx, "", filters).Return(mockProducts, nil).Once()

		// Act
		results, err := usecase.SearchProducts(ctx, "", filters)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, results)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Repository trả về lỗi", func(t *testing.T) {
		// Arrange
		filters := product.SearchFilters{Page: 1, Limit: 10}
		mockRepo.On("Search", ctx, "lỗi", filters).Return(nil, product.ErrCannotListProducts).Once()

		// Act
		results, err := usecase.SearchProducts(ctx, "lỗi", filters)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, results)
		assert.Equal(t, product.ErrCannotListProducts, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestSearchUsecase_SearchProducts_RepoError(t *testing.T) {
	// Arrange
	mockRepo := new(mockProductRepository)
	usecase := NewSearchUsecase(mockRepo)
	ctx := context.Background()
	query := "lỗi"

	// Tạo một struct filter để truyền vào hàm
	filters := product.SearchFilters{Page: 1, Limit: 10}

	// Giả lập repository trả về lỗi khi được gọi với đúng filters
	mockRepo.On("Search", ctx, query, filters).Return(nil, product.ErrCannotListProducts).Once()

	// Act
	// Gọi usecase với đúng chữ ký (truyền vào struct filters)
	results, err := usecase.SearchProducts(ctx, query, filters)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, results)
	assert.Equal(t, product.ErrCannotListProducts, err)
	mockRepo.AssertExpectations(t)
}

func TestSearchUsecase_GetSearchSuggestions(t *testing.T) {
	mockRepo := new(mockProductRepository)
	usecase := NewSearchUsecase(mockRepo)
	ctx := context.Background()
	query := "áo"

	mockSuggestions := []string{"Áo Thun", "Áo Khoác", "Áo Hoodie"}

	// Setup giả lập hàm GetSuggestions
	mockRepo.On("GetSuggestions", ctx, query, 10).Return(mockSuggestions, nil).Once()

	// Act
	suggestions, err := usecase.GetSearchSuggestions(ctx, query)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, suggestions)
	assert.Len(t, suggestions, 3)

	// ✅ Tránh panic nếu mảng rỗng
	if len(suggestions) >= 1 {
		assert.Equal(t, "Áo Thun", suggestions[0])
	}

	mockRepo.AssertExpectations(t)
}

func TestSearchUsecase_GetSearchSuggestions_RepoError(t *testing.T) {
	mockRepo := new(mockProductRepository)
	usecase := NewSearchUsecase(mockRepo)
	ctx := context.Background()
	query := "lỗi"

	// Giả lập repository trả về lỗi
	mockRepo.On("GetSuggestions", ctx, query, 10).Return(nil, product.ErrCannotListProducts).Once()

	// Act
	suggestions, err := usecase.GetSearchSuggestions(ctx, query)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, suggestions)
	assert.Equal(t, product.ErrCannotListProducts, err)
	mockRepo.AssertExpectations(t)
}
