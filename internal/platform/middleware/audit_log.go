package middleware

import (
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/common"
	"e-commerce-backend/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuditLogMiddleware tạo một middleware để ghi lại các thông tin truy cập quan trọng.
func AuditLogMiddleware(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Xử lý request trước
		c.Next()

		// Sau khi request đã được xử lý, tiến hành ghi log
		latency := time.Since(start)

		// Lấy userID từ context (nếu người dùng đã đăng nhập)
		var userID int64
		claimsValue, exists := c.Request.Context().Value(common.ClaimsContextKey).(*user.Claims)
		if exists && claimsValue != nil {
			userID = claimsValue.UserID
		}

		// Chuẩn bị các trường thông tin để ghi log
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status_code", c.Writer.Status()),
			zap.Duration("latency", latency),
			zap.String("ip_address", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		}

		// Chỉ thêm userID vào log nếu nó tồn tại
		if userID != 0 {
			fields = append(fields, zap.Int64("user_id", userID))
		}

		// Ghi log với level INFO
		log.Info("Audit Log: Request Handled", fields...)
	}
}
