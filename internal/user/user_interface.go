package user

import (
	"context"
	"e-commerce-backend/internal/product"
)

type UserUsecaseInterface interface {
	Register(fullName, email, password string) (*User, error)
	Login(email, password string) (string, string, error)
	GetUserByID(id int64) (*User, error)
	RefreshToken(refreshTokenString string) (string, error)
	Logout(userID int64) error
	GetViewedProducts(userID int64) ([]product.Product, error)
	RequestVerificationEmail(ctx context.Context, email string) error
	VerifyEmail(ctx context.Context, token string) error
}
