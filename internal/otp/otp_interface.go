package otp

import "context"

// Repository định nghĩa các phương thức truy vấn CSDL.
type Repository interface {
	Create(ctx context.Context, o *OTP) error
	Find(ctx context.Context, context, identifier, otpHash string) (*OTP, error)
	Delete(ctx context.Context, id int64) error
}

// Usecase định nghĩa logic nghiệp vụ.
type Usecase interface {
	GenerateAndSend(ctx context.Context, context, identifier, recipientEmail string) error
	Verify(ctx context.Context, context, identifier, plainOTP string) (bool, error)
}
