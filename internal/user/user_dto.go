package user

import "time"

// CreateUserRequest là DTO cho yêu cầu tạo người dùng.
type CreateUserRequest struct {
	FullName     string `json:"full_name" binding:"required,max=100"`     // Giới hạn 100 ký tự
	Email        string `json:"email" binding:"required,email,max=255"`   // Giới hạn 255 ký tự
	Password     string `json:"password" binding:"required,min=8,max=72"` // Bcrypt chỉ hỗ trợ tối đa 72 ký tự
	CaptchaToken string `json:"captcha_token" binding:"required"`
}

// UserResponse là DTO cho phản hồi thông tin người dùng.
type UserResponse struct {
	ID        int64     `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginRequest struct {
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required"`
	CaptchaToken string `json:"captcha_token" binding:"required"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
}

// RequestVerificationEmailRequest là DTO cho yêu cầu gửi lại email xác thực.
type RequestVerificationEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}
