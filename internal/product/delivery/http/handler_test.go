package http

import (
	"context"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/pkg/common"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- MOCK USECASE ---

type mockUsecase struct {
	mock.Mock
}

func (m *mockUsecase) CreateProduct(req product.CreateProductRequest) (*product.Product, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.Product), args.Error(1)
}
func (m *mockUsecase) GetProductDetails(ctx context.Context, id int64) (*product.Product, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.Product), args.Error(1)
}
func (m *mockUsecase) ListProducts(ctx context.Context, limit, offset int) ([]product.Product, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}
func (m *mockUsecase) UpdateProduct(ctx context.Context, id int64, req product.UpdateProductRequest) (*product.Product, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*product.Product), args.Error(1)
}
func (m *mockUsecase) DeleteProduct(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockUsecase) GetSuggestedProducts(productID int64) ([]product.Product, error) {
	args := m.Called(productID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}
func (m *mockUsecase) RecordProductView(ctx context.Context, userID, productID int64) error {
	return m.Called(ctx, userID, productID).Error(0)
}

// --- MOCK MIDDLEWARE ---

func fakeAuthMiddleware(userID int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := map[string]interface{}{
			"user_id": float64(userID),
			"role":    "seller",
		}
		c.Set(string(common.ClaimsContextKey), claims)
		c.Next()
	}
}

// --- TEST ---

func TestProductHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("GetSuggestedProducts - Thành công", func(t *testing.T) {
		mockUC := new(mockUsecase)
		handler := NewProductHandler(mockUC)
		productID := int64(1)
		mockProducts := []product.Product{{ID: 10, Name: "Sản phẩm gợi ý"}}

		// === PHẦN SỬA LỖI: Bỏ context khỏi lời gọi mock.On ===
		mockUC.On("GetSuggestedProducts", productID).Return(mockProducts, nil).Once()

		r := gin.New()
		r.GET("/products/:id/suggestions", handler.GetSuggestedProducts)

		req, _ := http.NewRequest("GET", "/products/1/suggestions", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockUC.AssertExpectations(t)
	})
	t.Run("DeleteProduct - Thành công", func(t *testing.T) {
		mockUC := new(mockUsecase)
		handler := NewProductHandler(mockUC)

		// === PHẦN SỬA LỖI: Dùng mock.Anything trực tiếp ===
		mockUC.On("DeleteProduct", mock.Anything, int64(2)).Return(nil).Once()

		r := gin.New()
		r.DELETE("/products/:id", handler.DeleteProduct)

		req, _ := http.NewRequest("DELETE", "/products/2", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, 200, w.Code)
		mockUC.AssertExpectations(t)
	})
}
