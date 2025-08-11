package middleware

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // Xử lý request trước

		// Sau khi request đã được xử lý, kiểm tra xem có lỗi không
		err := c.Errors.Last()
		if err == nil {
			return // Không có lỗi, thoát
		}

		// Kiểm tra kiểu lỗi
		if appErr, ok := err.Err.(*apperror.AppError); ok {
			c.AbortWithStatusJSON(appErr.StatusCode, appErr)
			return
		}

		// Nếu là lỗi khác, trả về lỗi 500 chung
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Lỗi hệ thống không xác định"})
	}
}
