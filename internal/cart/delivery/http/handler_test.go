package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/platform/middleware"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/common"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockCartUsecase là một mock implementation cho cart.Usecase interface.
type mockCartUsecase struct {
	mock.Mock
}

func (m *mockCartUsecase) AddToCart(ctx context.Context, userID int64, req cart.AddToCartRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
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

// setupTestRouter là hàm helper để tạo một Gin router cho việc test.
// Nó khởi tạo handler với mock usecase và gắn các middleware cần thiết.
func setupTestRouter(uc cart.Usecase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// Gắn ErrorHandler để xử lý lỗi một cách nhất quán
	router.Use(middleware.ErrorHandler())
	handler := NewCartHandler(uc)

	// Giả lập việc middleware xác thực đã chạy và thêm claims vào context
	authMiddleware := func(c *gin.Context) {
		// Middleware thật sự đặt một con trỏ *user.Claims vào context
		claims := &user.Claims{UserID: 1} // Mặc định userID là 1 cho các test case
		ctx := context.WithValue(c.Request.Context(), common.ClaimsContextKey, claims)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}

	cartRoutes := router.Group("/cart")
	cartRoutes.Use(authMiddleware)
	{
		cartRoutes.GET("", handler.GetCart)
		cartRoutes.POST("/items", handler.AddToCart)
		cartRoutes.PUT("/items/:itemId", handler.UpdateItemQuantity)
		cartRoutes.DELETE("/items/:itemId", handler.RemoveItem)
	}

	return router
}

// --- TEST CASES ---

func TestCartHandler_GetCart(t *testing.T) {
	t.Run("Thành công - Lấy giỏ hàng thành công", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		userID := int64(1)

		expectedCartView := &cart.CartView{
			ID:          100,
			UserID:      userID,
			TotalAmount: 150000,
			Items:       []cart.CartItemView{{ID: 1, ProductName: "Sản phẩm A"}},
		}

		mockUC.On("GetCartView", mock.Anything, userID).Return(expectedCartView, nil).Once()

		// Act
		req, _ := http.NewRequest(http.MethodGet, "/cart", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		var actualCartView cart.CartView
		err := json.Unmarshal(rr.Body.Bytes(), &actualCartView)
		assert.NoError(t, err)
		assert.Equal(t, expectedCartView.TotalAmount, actualCartView.TotalAmount)
		mockUC.AssertExpectations(t)
	})

	t.Run("Thất bại - Không tìm thấy giỏ hàng", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		userID := int64(1)

		mockUC.On("GetCartView", mock.Anything, userID).Return(nil, cart.ErrCartNotFound).Once()

		// Act
		req, _ := http.NewRequest(http.MethodGet, "/cart", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.Contains(t, rr.Body.String(), cart.ErrCartNotFound.Message)
		mockUC.AssertExpectations(t)
	})
}

func TestCartHandler_AddToCart(t *testing.T) {
	t.Run("Thành công - Thêm sản phẩm", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		userID := int64(1)
		reqBody := cart.AddToCartRequest{ProductVariantID: 2, Quantity: 1}

		mockUC.On("AddToCart", mock.Anything, userID, reqBody).Return(nil).Once()

		// Act
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/cart/items", bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNoContent, rr.Code)
		mockUC.AssertExpectations(t)
	})

	t.Run("Thất bại - Dữ liệu không hợp lệ", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)

		// Act
		// Gửi một body JSON không hợp lệ (quantity = 0)
		jsonBody := []byte(`{"product_variant_id": 1, "quantity": 0}`)
		req, _ := http.NewRequest(http.MethodPost, "/cart/items", bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusBadRequest, rr.Code)
		// Không cần assert mockUC.AssertExpectations(t) vì usecase không được gọi
	})

	t.Run("Thất bại - Hết hàng", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		userID := int64(1)
		reqBody := cart.AddToCartRequest{ProductVariantID: 3, Quantity: 99}

		mockUC.On("AddToCart", mock.Anything, userID, reqBody).Return(cart.ErrOutOfStock).Once()

		// Act
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/cart/items", bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Contains(t, rr.Body.String(), cart.ErrOutOfStock.Message)
		mockUC.AssertExpectations(t)
	})
}

func TestCartHandler_UpdateItemQuantity(t *testing.T) {
	cartItemID := int64(99)
	userID := int64(1)

	t.Run("Thành công - Cập nhật số lượng", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		newQuantity := 5
		reqBody := cart.UpdateItemRequest{Quantity: newQuantity}

		mockUC.On("UpdateItemQuantity", mock.Anything, userID, cartItemID, newQuantity).Return(nil).Once()

		// Act
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/cart/items/"+strconv.FormatInt(cartItemID, 10), bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNoContent, rr.Code)
		mockUC.AssertExpectations(t)
	})

	t.Run("Thất bại - Không có quyền", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		newQuantity := 5
		reqBody := cart.UpdateItemRequest{Quantity: newQuantity}

		mockUC.On("UpdateItemQuantity", mock.Anything, userID, cartItemID, newQuantity).Return(cart.ErrForbidden).Once()

		// Act
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/cart/items/"+strconv.FormatInt(cartItemID, 10), bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusForbidden, rr.Code)
		assert.Contains(t, rr.Body.String(), cart.ErrForbidden.Message)
		mockUC.AssertExpectations(t)
	})

	t.Run("Thất bại - Item không tồn tại", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		nonExistentItemID := int64(404)
		reqBody := cart.UpdateItemRequest{Quantity: 5}

		mockUC.On("UpdateItemQuantity", mock.Anything, userID, nonExistentItemID, 5).Return(cart.ErrCartItemNotFound).Once()

		// Act
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/cart/items/"+strconv.FormatInt(nonExistentItemID, 10), bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.Contains(t, rr.Body.String(), cart.ErrCartItemNotFound.Message)
		mockUC.AssertExpectations(t)
	})
}

func TestCartHandler_RemoveItem(t *testing.T) {
	cartItemID := int64(99)
	userID := int64(1)

	t.Run("Thành công - Xóa sản phẩm", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)

		mockUC.On("RemoveItem", mock.Anything, userID, cartItemID).Return(nil).Once()

		// Act
		req, _ := http.NewRequest(http.MethodDelete, "/cart/items/"+strconv.FormatInt(cartItemID, 10), nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNoContent, rr.Code)
		mockUC.AssertExpectations(t)
	})

	t.Run("Thất bại - Item không tồn tại hoặc không thuộc sở hữu", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		nonExistentItemID := int64(404)

		mockUC.On("RemoveItem", mock.Anything, userID, nonExistentItemID).Return(cart.ErrCartItemNotFound).Once()

		// Act
		req, _ := http.NewRequest(http.MethodDelete, "/cart/items/"+strconv.FormatInt(nonExistentItemID, 10), nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.Contains(t, rr.Body.String(), cart.ErrCartItemNotFound.Message)
		mockUC.AssertExpectations(t)
	})

	t.Run("Thất bại - Usecase trả về lỗi khác", func(t *testing.T) {
		// Arrange
		mockUC := new(mockCartUsecase)
		router := setupTestRouter(mockUC)
		genericError := errors.New("một lỗi hệ thống nào đó")

		mockUC.On("RemoveItem", mock.Anything, userID, cartItemID).Return(genericError).Once()

		// Act
		req, _ := http.NewRequest(http.MethodDelete, "/cart/items/"+strconv.FormatInt(cartItemID, 10), nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		mockUC.AssertExpectations(t)
	})
}
