package middleware

import (
	"bytes"
	"e-commerce-backend/pkg/apperror"
	"encoding/json"
	"io/ioutil"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CaptchaRequest là struct để đọc token từ body của request.
// Chúng ta cần làm điều này vì body của request chỉ có thể đọc được một lần.
type CaptchaRequest struct {
	CaptchaToken string `json:"captcha_token"`
}

// verifyCaptcha là hàm giả lập việc gọi đến API của Google.
// Trong thực tế, bạn sẽ dùng http.Post để gửi token đến reCAPTCHA API.
func verifyCaptcha(token string) bool {
	// Logic giả lập:
	// Nếu token là "mock-captcha-success", coi như thành công.
	// Trong thực tế, bạn sẽ triển khai logic gọi API ở đây.
	if token == "mock-captcha-success" {
		return true
	}

	// Logic thực tế sẽ như sau:
	// secretKey := "YOUR_RECAPTCHA_SECRET_KEY"
	// resp, err := http.PostForm("https://www.google.com/recaptcha/api/siteverify",
	//     url.Values{"secret": {secretKey}, "response": {token}})
	// if err != nil {
	//     return false
	// }
	// defer resp.Body.Close()
	// var result map[string]interface{}
	// json.NewDecoder(resp.Body).Decode(&result)
	// return result["success"].(bool)

	return false
}

// CaptchaMiddleware tạo một middleware để xác minh reCAPTCHA token.
func CaptchaMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Đọc body của request
		bodyBytes, err := ioutil.ReadAll(c.Request.Body)
		if err != nil {
			c.Error(apperror.NewError(http.StatusBadRequest, "Không thể đọc nội dung request.", err))
			c.Abort()
			return
		}

		// Tạo lại một bản sao của body để các handler sau vẫn có thể đọc được
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))

		// Parse body để lấy captcha token
		var req CaptchaRequest
		if err := json.Unmarshal(bodyBytes, &req); err != nil {
			c.Error(apperror.NewError(http.StatusBadRequest, "Dữ liệu request không hợp lệ.", err))
			c.Abort()
			return
		}

		// Gọi hàm xác minh
		if !verifyCaptcha(req.CaptchaToken) {
			c.Error(apperror.NewError(http.StatusForbidden, "Xác minh CAPTCHA thất bại.", nil))
			c.Abort()
			return
		}

		// Nếu thành công, đặt lại body và tiếp tục
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
		c.Next()
	}
}
