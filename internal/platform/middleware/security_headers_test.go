package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSecurityHeadersMiddleware(t *testing.T) {
	// 1. Arrange
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Áp dụng middleware (sửa tên hàm cho đúng)
	router.Use(SecurityHeaders())

	// Tạo một endpoint test
	router.GET("/test-headers", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// 2. Act
	req, _ := http.NewRequest(http.MethodGet, "/test-headers", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 3. Assert
	// Kiểm tra xem response có đúng là 200 OK không
	assert.Equal(t, http.StatusOK, w.Code)

	// Kiểm tra sự tồn tại và giá trị của từng header bảo mật
	headers := w.Header()

	// Dòng mới được thêm vào để kiểm tra CSP
	expectedCSP := "default-src 'self'; script-src 'self'; style-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none';"
	assert.Equal(t, expectedCSP, headers.Get("Content-Security-Policy"))

	assert.Equal(t, "nosniff", headers.Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", headers.Get("X-Frame-Options"))
	assert.Equal(t, "1; mode=block", headers.Get("X-XSS-Protection"))

	// In ra để xem
	t.Log("Response Headers:", headers)
}
