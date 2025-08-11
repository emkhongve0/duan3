package middleware

import (
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AdminMiddleware kiểm tra xem người dùng có quyền admin không.
// Middleware này PHẢI được chạy SAU AuthMiddleware.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, exists := c.Request.Context().Value(common.ClaimsContextKey).(jwt.MapClaims)
		if !exists {
			// Lỗi này không nên xảy ra nếu AuthMiddleware được chạy trước
			err := apperror.NewError(http.StatusForbidden, "Không tìm thấy thông tin xác thực.", nil)
			c.AbortWithStatusJSON(err.StatusCode, err)
			return
		}

		role, ok := claims["role"].(string)
		if !ok || role != "admin" {
			err := apperror.NewError(http.StatusForbidden, "Bạn không có quyền truy cập chức năng này.", nil)
			c.AbortWithStatusJSON(err.StatusCode, err)
			return
		}

		c.Next()
	}
}