package http

import (
	"context"
	"e-commerce-backend/config"

	platformjwt "e-commerce-backend/internal/platform/jwt"
	"e-commerce-backend/internal/platform/middleware"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/common"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock UserUsecase đã được cập nhật ---
type mockUserUsecase struct {
	mock.Mock
}

func (m *mockUserUsecase) Register(fullName, email, password string) (*user.User, error) { /*...*/
	return nil, nil
}
func (m *mockUserUsecase) Login(email, password string) (string, string, error) { /*...*/
	return "", "", nil
}
func (m *mockUserUsecase) GetUserByID(id int64) (*user.User, error) { /*...*/ return nil, nil }
func (m *mockUserUsecase) RefreshToken(refreshTokenString string) (string, error) { /*...*/
	return "", nil
}
func (m *mockUserUsecase) Logout(userID int64) error {
	args := m.Called(userID)
	return args.Error(0)
}
func (m *mockUserUsecase) GetViewedProducts(userID int64) ([]product.Product, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}
func (m *mockUserUsecase) RequestVerificationEmail(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}
func (m *mockUserUsecase) VerifyEmail(ctx context.Context, token string) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *mockUserUsecase) UpdateProfile(userID int64, fullName string) (*user.User, error) {
	args := m.Called(userID, fullName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func TestLogoutHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockCfg := config.Config{
		JWTAccessTokenSecret:    "test-secret",
		JWTAccessTokenExpiresIn: "1m",
	}

	t.Run("Test Case 1: Đăng xuất thành công", func(t *testing.T) {
		mockUsecase := new(mockUserUsecase)
		userID := int64(123)
		mockUsecase.On("Logout", userID).Return(nil).Once()

		handler := NewUserHandler(mockUsecase)
		router := gin.New()
		authMiddleware := AuthMiddleware(mockCfg)
		router.POST("/logout", authMiddleware, handler.Logout)

		userRole := "customer"
		token, _ := platformjwt.GenerateToken(userID, userRole, mockCfg.JWTAccessTokenSecret, time.Minute)

		req, _ := http.NewRequest(http.MethodPost, "/logout", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Đăng xuất thành công")
		mockUsecase.AssertExpectations(t)
	})

	t.Run("Test Case 2: Đăng xuất thất bại do không có token", func(t *testing.T) {
		mockUsecase := new(mockUserUsecase)
		handler := NewUserHandler(mockUsecase)
		router := gin.New()
		authMiddleware := AuthMiddleware(mockCfg)
		router.POST("/logout", authMiddleware, handler.Logout)

		req, _ := http.NewRequest(http.MethodPost, "/logout", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestRateLimiterMiddleware(t *testing.T) {
	// 1. Arrange
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Sử dụng hàm tạo middleware từ package platform
	rateLimitMiddleware := middleware.RateLimiterMiddleware("3-M")

	router.GET("/test-rate-limit", rateLimitMiddleware, func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// 2. Act & Assert
	t.Run("Test rate limiter", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			req, _ := http.NewRequest(http.MethodGet, "/test-rate-limit", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code, "Lần gọi thứ %d nên thành công", i+1)
		}

		req, _ := http.NewRequest(http.MethodGet, "/test-rate-limit", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusTooManyRequests, w.Code, "Lần gọi thứ 4 nên bị chặn")
	})
}

func TestGetViewedProductsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockUsecase := new(mockUserUsecase)
	handler := NewUserHandler(mockUsecase)
	router := gin.New()
	router.GET("/users/me/viewed-products", handler.GetViewedProducts)

	userID := int64(1)
	mockProducts := []product.Product{{ID: 10, Name: "Viewed Product 1"}}
	mockUsecase.On("GetViewedProducts", userID).Return(mockProducts, nil).Once()

	req, _ := http.NewRequest(http.MethodGet, "/users/me/viewed-products", nil)
	claims := jwt.MapClaims{"user_id": float64(userID)}
	ctx, w := createContextWithClaims(req, claims)

	router.HandleContext(ctx)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Viewed Product 1")
	mockUsecase.AssertExpectations(t)
}

// Hàm tiện ích để tạo context với claims
func createContextWithClaims(req *http.Request, claims jwt.MapClaims) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	ctx.Request = ctx.Request.WithContext(context.WithValue(ctx.Request.Context(), common.ClaimsContextKey, claims))
	return ctx, w
}
