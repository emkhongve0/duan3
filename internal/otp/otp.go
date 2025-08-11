package otp

import "time"

const (
	// Định nghĩa context để có thể tái sử dụng module OTP cho các tính năng khác
	ContextOrderTracking = "order_tracking"
)

// OTP là entity đại diện cho một bản ghi OTP trong CSDL.
type OTP struct {
	ID         int64
	Context    string
	Identifier string // Ví dụ: order_code
	OTPHash    string
	ExpiresAt  time.Time
	CreatedAt  time.Time
}
