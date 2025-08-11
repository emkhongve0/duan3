package http

import (
	"context"
	"e-commerce-backend/internal/platform/middleware"
	"e-commerce-backend/internal/product"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock SearchUsecase ---
// mockSearchUsecase là một mock cho SearchUsecaseInterface.
type mockSearchUsecase struct {
	mock.Mock
}

func (m *mockSearchUsecase) SearchProducts(ctx context.Context, query string, filters product.SearchFilters) ([]product.Product, error) {
	args := m.Called(ctx, query, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}

func (m *mockSearchUsecase) GetSearchSuggestions(ctx context.Context, query string) ([]string, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

// --- Test Cases ---

func TestSearchHandler_GetSearchSuggestions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Thành công", func(t *testing.T) {
		// Arrange
		mockUsecase := new(mockSearchUsecase)
		handler := NewSearchHandler(mockUsecase)

		mockSuggestions := []string{"Áo thun", "Áo khoác"}
		query := "áo"
		mockUsecase.On("GetSearchSuggestions", mock.Anything, query).Return(mockSuggestions, nil).Once()

		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)
		c.Request, _ = http.NewRequest(http.MethodGet, "/v1/products/suggestions?q="+query, nil)

		// Act
		handler.GetSearchSuggestions(c)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		var responseBody []string
		err := json.Unmarshal(rr.Body.Bytes(), &responseBody)
		assert.NoError(t, err)
		assert.Equal(t, mockSuggestions, responseBody)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("Usecase trả về lỗi", func(t *testing.T) {
		// Arrange
		mockUsecase := new(mockSearchUsecase)
		handler := NewSearchHandler(mockUsecase)

		query := "áo"
		mockUsecase.On("GetSearchSuggestions", mock.Anything, query).Return(nil, product.ErrCannotListProducts).Once()

		rr := httptest.NewRecorder()
		c, router := gin.CreateTestContext(rr)
		// === PHẦN SỬA LỖI ===
		// Gọi ErrorHandler từ package "middleware"
		router.Use(middleware.ErrorHandler())
		router.GET("/test", handler.GetSearchSuggestions)
		c.Request, _ = http.NewRequest(http.MethodGet, "/test?q="+query, nil)

		// Act
		router.ServeHTTP(rr, c.Request)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		mockUsecase.AssertExpectations(t)
	})
}

func TestSearchHandler_SearchProducts_WithFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Thành công với đầy đủ filter và sort", func(t *testing.T) {
		// Arrange
		mockUsecase := new(mockSearchUsecase)
		handler := NewSearchHandler(mockUsecase)

		mockProducts := []product.Product{{ID: 1, Name: "Áo Thun Đen"}}

		// Đây là struct filters mà chúng ta mong đợi handler sẽ tạo ra từ URL
		expectedFilters := product.SearchFilters{
			Page:       2,
			Limit:      20,
			MinPrice:   floatPtr(100.0),
			CategoryID: int64Ptr(5),
			SortBy:     "price_desc",
		}
		query := "áo"

		// Mong đợi usecase được gọi với đúng query và struct filters này
		mockUsecase.On("SearchProducts", mock.Anything, query, expectedFilters).Return(mockProducts, nil).Once()

		// Tạo request với đầy đủ query param
		url := "/search?q=áo&page=2&limit=20&min_price=100&category_id=5&sort_by=price_desc"
		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)
		c.Request, _ = http.NewRequest(http.MethodGet, url, nil)

		// Act
		handler.SearchProducts(c)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		mockUsecase.AssertExpectations(t) // Quan trọng nhất: kiểm tra usecase có được gọi đúng cách không
	})

	t.Run("Thành công khi không có query, chỉ có filter", func(t *testing.T) {
		// Arrange
		mockUsecase := new(mockSearchUsecase)
		handler := NewSearchHandler(mockUsecase)

		expectedFilters := product.SearchFilters{
			Page:     1,  // default
			Limit:    10, // default
			MaxPrice: floatPtr(500.0),
			SortBy:   "newest", // default
		}

		mockUsecase.On("SearchProducts", mock.Anything, "", expectedFilters).Return([]product.Product{}, nil).Once()

		url := "/search?max_price=500"
		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)
		c.Request, _ = http.NewRequest(http.MethodGet, url, nil)

		// Act
		handler.SearchProducts(c)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		mockUsecase.AssertExpectations(t)
	})
}

// --- Hàm trợ giúp để tạo con trỏ ---
func floatPtr(f float64) *float64 { return &f }
func int64Ptr(i int64) *int64     { return &i }
