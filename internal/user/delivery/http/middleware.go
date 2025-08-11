package http

import (
	"context"
	"e-commerce-backend/config"
	"e-commerce-backend/internal/platform/jwt"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	// KHÔNG import "github.com/golang-jwt/jwt/v5" ở đây nữa
)

// AuthMiddleware tạo ra một middleware của Gin để xác thực token JWT.
func AuthMiddleware(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			appErr := apperror.NewError(http.StatusUnauthorized, "Yêu cầu thiếu header Authorization.", nil)
			c.AbortWithStatusJSON(appErr.StatusCode, appErr)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			appErr := apperror.NewError(http.StatusUnauthorized, "Header Authorization không đúng định dạng.", nil)
			c.AbortWithStatusJSON(appErr.StatusCode, appErr)
			return
		}

		tokenString := parts[1]
		claims, err := jwt.ValidateToken(tokenString, cfg.JWTAccessTokenSecret)
		if err != nil {
			appErr := apperror.NewError(http.StatusUnauthorized, "Token không hợp lệ.", err)
			c.AbortWithStatusJSON(appErr.StatusCode, appErr)
			return
		}

		// Lưu toàn bộ claims vào context với key chuẩn
		ctx := context.WithValue(c.Request.Context(), common.ClaimsContextKey, claims)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}