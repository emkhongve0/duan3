package usecase

import (
	"context"
	"crypto/sha256"
	"e-commerce-backend/internal/otp"
	"e-commerce-backend/pkg/generator" // Import utils để băm
	"fmt"
	"time"
	// "e-commerce-backend/internal/platform/email" // Sẽ tích hợp sau
)

type OTPUsecase struct {
	repo otp.Repository
	// emailSender email.Sender // Sẽ tích hợp sau
}

func NewOTPUsecase(repo otp.Repository) otp.Usecase {
	return &OTPUsecase{repo: repo}
}

func (uc *OTPUsecase) GenerateAndSend(ctx context.Context, context, identifier, recipientEmail string) error {
	// 1. Sinh mã OTP ngẫu nhiên (6 chữ số)
	plainOTP := generator.GenerateVoucherCode("", 6) // Tái sử dụng hàm sinh mã

	// 2. Băm mã OTP để lưu vào CSDL
	otpHash := fmt.Sprintf("%x", sha256.Sum256([]byte(plainOTP)))

	// 3. Tạo bản ghi OTP mới
	newOTP := &otp.OTP{
		Context:    context,
		Identifier: identifier,
		OTPHash:    otpHash,
		ExpiresAt:  time.Now().Add(5 * time.Minute), // OTP có hiệu lực 5 phút
	}

	if err := uc.repo.Create(ctx, newOTP); err != nil {
		return err
	}

	// 4. Gửi email (Tạm thời chỉ in ra console)
	fmt.Printf("-----> Gửi OTP đến %s: %s\n", recipientEmail, plainOTP)
	// err := uc.emailSender.Send(recipientEmail, "Mã xác thực đơn hàng", "Mã OTP của bạn là: "+plainOTP)
	// return err

	return nil
}

func (uc *OTPUsecase) Verify(ctx context.Context, context, identifier, plainOTP string) (bool, error) {
	// 1. Băm mã OTP người dùng nhập vào để so sánh
	otpHash := fmt.Sprintf("%x", sha256.Sum256([]byte(plainOTP)))

	// 2. Tìm OTP trong CSDL
	foundOTP, err := uc.repo.Find(ctx, context, identifier, otpHash)
	if err != nil {
		return false, err
	}
	if foundOTP == nil {
		return false, nil // OTP sai hoặc hết hạn
	}

	// 3. (Quan trọng) Xóa OTP đã sử dụng để tránh bị dùng lại
	_ = uc.repo.Delete(ctx, foundOTP.ID)

	return true, nil
}
