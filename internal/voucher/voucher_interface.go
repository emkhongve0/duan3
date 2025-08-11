package voucher

import (
	"context"
	"database/sql"
	"time"
)

// UsecaseInterface định nghĩa logic nghiệp vụ.
type UsecaseInterface interface {
	// Admin
	Create(ctx context.Context, req CreateVoucherRequest) (*Voucher, error)
	BulkCreate(ctx context.Context, req BulkCreateVoucherRequest) (*BulkCreateVoucherResponse, error)
	Update(ctx context.Context, voucherID int64, req UpdateVoucherRequest) (*Voucher, error) // <<< THÊM DÒNG NÀY
	Delete(ctx context.Context, voucherID int64) error
	UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error
	ListAvailableForUser(ctx context.Context, userID int64) ([]VoucherPublicView, error)

	// Client
	ApplyToCart(ctx context.Context, userID int64, code string) (*ApplyVoucherResponse, error)
	GetByCode(ctx context.Context, code string) (*Voucher, error)
}

// RepositoryInterface định nghĩa các phương thức truy vấn CSDL.
type RepositoryInterface interface {
	Create(ctx context.Context, v *Voucher) error
	GetByCode(ctx context.Context, code string) (*Voucher, error)
	GetByID(ctx context.Context, id int64) (*Voucher, error) // <<< THÊM DÒNG NÀY
	Update(ctx context.Context, v *Voucher) error            // <<< THÊM DÒNG NÀY
	Delete(ctx context.Context, id int64) error
	IncrementUsage(tx *sql.Tx, id int64) error // Dùng trong transaction khi đặt hàng
	UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error
	FindAllAvailableForUser(ctx context.Context, userID int64, now time.Time) ([]Voucher, error)
	GetProductCategories(ctx context.Context, productIDs []int64) (map[int64][]int64, error)
	HasUserUsedVoucher(ctx context.Context, userID int64, voucherID int64) (bool, error)
}
