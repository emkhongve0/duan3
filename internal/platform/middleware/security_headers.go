package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders trả về một middleware giúp thêm các HTTP header bảo mật.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Content-Security-Policy (CSP) giúp ngăn chặn các cuộc tấn công XSS.
		// 'self' chỉ cho phép tài nguyên được tải từ cùng một nguồn (tên miền) của trang web.
		// Bạn có thể cần mở rộng chính sách này nếu sử dụng CDN hoặc các dịch vụ bên thứ ba.
		// Ví dụ: script-src 'self' https://cdn.jsdelivr.net;
		csp := "default-src 'self'; script-src 'self'; style-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none';"

		c.Header("Content-Security-Policy", csp)
		// Ngăn trình duyệt đoán kiểu nội dung, giảm nguy cơ tấn công liên quan đến MIME type.
		c.Header("X-Content-Type-Options", "nosniff")
		// Ngăn trang web của bạn bị hiển thị trong một <iframe>, chống lại các cuộc tấn công clickjacking.
		c.Header("X-Frame-Options", "DENY")
		// Kích hoạt bộ lọc XSS tích hợp sẵn trong các trình duyệt hiện đại.
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Next()
	}
}
