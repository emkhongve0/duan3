package voucher

import "time"

// VoucherType định nghĩa kiểu giảm giá (giống ENUM trong CSDL).
type VoucherType string

// ApplyType định nghĩa phạm vi áp dụng của voucher.
type ApplyType string // <<< THÊM MỚI

const (
	FixedAmount               VoucherType = "fixed_amount"
	Percentage                VoucherType = "percentage"
	ApplyToAll                ApplyType   = "all"               // <<< THÊM MỚI
	ApplyToSpecificProducts   ApplyType   = "specific_products" // <<< THÊM MỚI
	ApplyToSpecificCategories ApplyType   = "specific_categories"
)

// Voucher ánh xạ bảng 'vouchers'.
type Voucher struct {
	ID            int64
	Code          string
	Type          VoucherType
	Value         float64
	MinOrderValue float64
	MaxDiscount   float64
	Quantity      int
	UsedQuantity  int
	StartTime     time.Time
	EndTime       time.Time
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time

	ApplyTo     ApplyType
	ProductIDs  []int64
	CategoryIDs []int64
	Description string
}

// OrderVoucher ánh xạ bảng 'order_vouchers'.
type OrderVoucher struct {
	OrderID        int64
	VoucherCode    string
	DiscountAmount float64
}
