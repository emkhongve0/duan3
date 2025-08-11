package middleware

import (
	"e-commerce-backend/internal/blacklist"
	"e-commerce-backend/pkg/apperror"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BlacklistMiddleware tạo một middleware để kiểm tra IP của request.
func BlacklistMiddleware(uc blacklist.Usecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()

		isBlocked, err := uc.IsBlocked(c.Request.Context(), blacklist.IP, clientIP)
		if err != nil {
			// Nếu có lỗi CSDL, ghi log và cho qua để không ảnh hưởng người dùng.
			// logger.Error("Lỗi kiểm tra blacklist", err)
			c.Next()
			return
		}

		if isBlocked {
			// Nếu IP bị chặn, trả về lỗi Forbidden và dừng xử lý.
			err := apperror.NewError(http.StatusForbidden, "Truy cập bị từ chối.", nil)
			c.AbortWithStatusJSON(err.StatusCode, err)
			return
		}

		c.Next()
	}
}
