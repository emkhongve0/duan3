package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"e-commerce-backend/config"
	"e-commerce-backend/internal/platform/email" // <<< IMPORT QUAN TRỌNG
	"e-commerce-backend/internal/platform/jwt"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/utils"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Đảm bảo UserUsecase tuân thủ UserUsecaseInterface
var _ user.UserUsecaseInterface = (*UserUsecase)(nil)

type UserUsecase struct {
	userRepo    user.UserRepository
	cfg         config.Config
	emailSender email.Sender
}

func NewUserUsecase(repo user.UserRepository, cfg config.Config, emailSender email.Sender) user.UserUsecaseInterface {
	return &UserUsecase{
		userRepo:    repo,
		cfg:         cfg,
		emailSender: emailSender,
	}
}

func (uc *UserUsecase) Register(fullName, emailAddr, password string) (*user.User, error) {
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, user.ErrPasswordProcess
	}

	newUser := &user.User{
		FullName:  fullName,
		Email:     emailAddr,
		Password:  hashedPassword,
		Role:      "customer",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := uc.userRepo.Create(newUser); err != nil {
		if strings.Contains(err.Error(), "users_email_key") {
			return nil, user.ErrEmailExisted
		}
		return nil, user.ErrCannotCreateUser
	}

	go func() {
		_ = uc.generateAndSendVerificationEmail(context.Background(), newUser)
	}()

	return newUser, nil
}

func (uc *UserUsecase) generateAndSendVerificationEmail(ctx context.Context, u *user.User) error {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	plainToken := base64.URLEncoding.EncodeToString(tokenBytes)
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(plainToken)))
	expiresAt := time.Now().Add(15 * time.Minute)

	err := uc.userRepo.StoreVerificationToken(u.ID, tokenHash, user.VerificationTokenContext_EmailVerification, expiresAt)
	if err != nil {
		return err
	}

	verificationLink := fmt.Sprintf("http://localhost:8080/v1/users/verify-email?token=%s", plainToken)
	subject := "Xác nhận địa chỉ email của bạn"
	body := fmt.Sprintf("Chào %s,\n\nVui lòng nhấn vào link sau để xác nhận email: %s\nLink sẽ hết hạn sau 15 phút.", u.FullName, verificationLink)

	return uc.emailSender.Send(u.Email, subject, body)
}

// === PHƯƠNG THỨC BỊ THIẾU ĐÃ ĐƯỢC TRIỂN KHAI ===
func (uc *UserUsecase) RequestVerificationEmail(ctx context.Context, email string) error {
	foundUser, err := uc.userRepo.GetByEmail(email)
	if err != nil {
		// Kể cả khi không tìm thấy user, vẫn trả về nil để tránh lộ thông tin email nào đã đăng ký.
		return nil
	}
	if foundUser.IsEmailVerified {
		// Email đã được xác thực rồi, không cần gửi lại.
		return nil
	}
	// Gửi lại email xác thực.
	return uc.generateAndSendVerificationEmail(ctx, foundUser)
}

func (uc *UserUsecase) VerifyEmail(ctx context.Context, token string) error {
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
	foundUser, err := uc.userRepo.FindUserByVerificationToken(tokenHash, user.VerificationTokenContext_EmailVerification)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if foundUser == nil {
		return apperror.NewError(http.StatusBadRequest, "Link xác thực không hợp lệ hoặc đã hết hạn.", nil)
	}
	if foundUser.IsEmailVerified {
		return apperror.NewError(http.StatusBadRequest, "Email này đã được xác thực từ trước.", nil)
	}
	if err := uc.userRepo.SetEmailVerified(foundUser.ID); err != nil {
		return apperror.ErrInternal(err)
	}
	_ = uc.userRepo.DeleteVerificationToken(tokenHash)
	return nil
}

// --- CÁC HÀM CŨ ---
func (uc *UserUsecase) Login(email, password string) (string, string, error) {
	foundUser, err := uc.userRepo.GetByEmail(email)
	if err != nil {
		if err == user.ErrUserNotFound {
			return "", "", user.ErrInvalidCredentials
		}
		return "", "", apperror.ErrInternal(err)
	}

	if foundUser.LockedUntil.Valid && foundUser.LockedUntil.Time.After(time.Now()) {
		return "", "", user.ErrAccountLocked
	}

	if !utils.CheckPasswordHash(password, foundUser.Password) {
		_ = uc.userRepo.HandleFailedLogin(foundUser)
		return "", "", user.ErrInvalidCredentials
	}

	_ = uc.userRepo.ResetFailedAttempts(foundUser.ID)

	accessDuration, _ := time.ParseDuration(uc.cfg.JWTAccessTokenExpiresIn)
	accessToken, err := jwt.GenerateToken(foundUser.ID, foundUser.Role, uc.cfg.JWTAccessTokenSecret, accessDuration)
	if err != nil {
		return "", "", apperror.ErrInternal(err)
	}

	refreshDuration, _ := time.ParseDuration(uc.cfg.JWTRefreshTokenExpiresIn)
	refreshToken, err := jwt.GenerateToken(foundUser.ID, foundUser.Role, uc.cfg.JWTRefreshTokenSecret, refreshDuration)
	if err != nil {
		return "", "", apperror.ErrInternal(err)
	}

	if err := uc.userRepo.UpdateRefreshToken(foundUser.ID, refreshToken); err != nil {
		return "", "", apperror.ErrInternal(err)
	}

	return accessToken, refreshToken, nil
}
func (uc *UserUsecase) GetUserByID(id int64) (*user.User, error) {
	return uc.userRepo.GetByID(id)
}
func (uc *UserUsecase) RefreshToken(refreshTokenString string) (string, error) {
	claims, err := jwt.ValidateToken(refreshTokenString, uc.cfg.JWTRefreshTokenSecret)
	if err != nil {
		return "", apperror.ErrUnauthorized(err)
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return "", apperror.ErrUnauthorized(errors.New("token không chứa user id"))
	}

	foundUser, err := uc.userRepo.GetByID(int64(userID))
	if err != nil {
		return "", apperror.ErrUnauthorized(err)
	}

	if !foundUser.RefreshToken.Valid || foundUser.RefreshToken.String != refreshTokenString {
		return "", apperror.NewError(http.StatusUnauthorized, "Refresh token không khớp hoặc đã bị thu hồi.", nil)
	}

	accessDuration, _ := time.ParseDuration(uc.cfg.JWTAccessTokenExpiresIn)
	newAccessToken, err := jwt.GenerateToken(foundUser.ID, foundUser.Role, uc.cfg.JWTAccessTokenSecret, accessDuration)
	if err != nil {
		return "", apperror.ErrInternal(err)
	}

	return newAccessToken, nil
}
func (uc *UserUsecase) Logout(userID int64) error {
	return uc.userRepo.UpdateRefreshToken(userID, "")
}
func (uc *UserUsecase) GetViewedProducts(userID int64) ([]product.Product, error) {
	const limit = 20
	return uc.userRepo.GetViewedProducts(userID, limit)
}
