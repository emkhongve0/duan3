package user

import (
	"database/sql"
	"e-commerce-backend/internal/product"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	VerificationTokenContext_EmailVerification = "email_verification"
)

// User là entity đại diện cho người dùng trong domain.
type User struct {
	ID                  int64
	FullName            string
	Email               string
	Password            string
	Role                string
	IsEmailVerified     bool
	RefreshToken        sql.NullString
	CreatedAt           time.Time
	UpdatedAt           time.Time
	FailedLoginAttempts int
	LockedUntil         sql.NullTime
}

// UserRepository định nghĩa interface cho các thao tác với dữ liệu User.
// Việc định nghĩa interface ở đây tuân thủ Dependency Inversion Principle.
type UserRepository interface {
	Create(user *User) error
	GetByID(id int64) (*User, error)
	GetByEmail(email string) (*User, error)
	UpdateRefreshToken(userID int64, refreshToken string) error
	GetViewedProducts(userID int64, limit int) ([]product.Product, error)
	ResetFailedAttempts(userID int64) error
	HandleFailedLogin(user *User) error
	SetEmailVerified(userID int64) error
	StoreVerificationToken(userID int64, tokenHash, context string, expiresAt time.Time) error
	FindUserByVerificationToken(tokenHash, context string) (*User, error)
	DeleteVerificationToken(tokenHash string) error
}

type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}
