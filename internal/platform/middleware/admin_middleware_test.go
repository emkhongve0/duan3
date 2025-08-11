package middleware

import (
	"context"
	"e-commerce-backend/pkg/common"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestAdminMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Test Case 1: Người dùng là Admin - Được phép truy cập", func(t *testing.T) {
		// Arrange
		router := gin.New()
		router.Use(AdminMiddleware())
		router.GET("/admin-only", func(c *gin.Context) {
			c.Status(http.StatusOK) // Nếu middleware cho qua, handler này sẽ được chạy
		})

		// Tạo claims giả của một admin
		adminClaims := jwt.MapClaims{"role": "admin"}
		req, _ := http.NewRequest(http.MethodGet, "/admin-only", nil)
		w := httptest.NewRecorder()

		// Tạo context "giả" và đưa claims vào
		// Đây là bước giả lập AuthMiddleware đã chạy trước đó
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = req
		ctx.Request = ctx.Request.WithContext(context.WithValue(ctx.Request.Context(), common.ClaimsContextKey, adminClaims))

		// Act
		router.HandleContext(ctx)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Test Case 2: Người dùng là Customer - Bị từ chối", func(t *testing.T) {
		// Arrange
		router := gin.New()
		router.Use(AdminMiddleware())
		router.GET("/admin-only", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		customerClaims := jwt.MapClaims{"role": "customer"}
		req, _ := http.NewRequest(http.MethodGet, "/admin-only", nil)
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = req
		ctx.Request = ctx.Request.WithContext(context.WithValue(ctx.Request.Context(), common.ClaimsContextKey, customerClaims))

		// Act
		router.HandleContext(ctx)

		// Assert
		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "Bạn không có quyền truy cập chức năng này.")
	})

	t.Run("Test Case 3: Không có thông tin xác thực - Bị từ chối", func(t *testing.T) {
		// Arrange
		router := gin.New()
		router.Use(AdminMiddleware())
		router.GET("/admin-only", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req, _ := http.NewRequest(http.MethodGet, "/admin-only", nil)
		w := httptest.NewRecorder()
		// Không thêm bất kỳ claims nào vào context

		// Act
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "Không tìm thấy thông tin xác thực.")
	})
}