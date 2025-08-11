package order

import (
	"database/sql"
	"time"
)

const (
	StatusPendingConfirmation = "pending_confirmation" // Chờ xác nhận
	StatusConfirmed           = "confirmed"            // Đã xác nhận
	StatusPreparing           = "preparing"            // Đang chuẩn bị hàng
	StatusShipping            = "shipping"             // Đang giao
	StatusCompleted           = "completed"            // Đã giao
	StatusCancelled           = "cancelled"            // Đã hủy
	StatusReturned            = "returned"             // Đã hoàn hàng
)

const (
	ReturnStatusPending    = "pending"
	ReturnStatusApproved   = "approved"
	ReturnStatusRejected   = "rejected"
	ReturnStatusProcessing = "processing"
	ReturnStatusCompleted  = "completed"
)

type Order struct {
	ID                 int64
	UserID             int64
	OrderCode          string
	SubTotal           float64 // <<< THÊM MỚI
	DiscountAmount     float64 // <<< THÊM MỚI
	TotalAmount        float64
	AppliedVoucherCode sql.NullString // <<< THÊM MỚI
	Status             string
	ShippingAddress    string
	Items              []OrderItem
	CreatedAt          time.Time
	UpdatedAt          time.Time
	CancelReason       sql.NullString
	CancelledAt        sql.NullTime
}

// --- THÊM MỚI: Struct cho lịch sử trạng thái ---
type OrderStatusHistory struct {
	ID        int64
	OrderID   int64
	Status    string
	Notes     string
	CreatedAt time.Time
}

type OrderItem struct {
	ID                 int64
	OrderID            int64
	ProductVariantID   int64
	Quantity           int
	Price              float64 // Giá tại thời điểm mua
	FlashSaleProductID *int64
}

// --- CÁC STRUCT MỚI CHO TÍNH NĂNG TRẢ HÀNG ---

type ReturnRequest struct {
	ID        int64
	OrderID   int64
	UserID    int64
	Reason    string
	Status    string
	Items     []ReturnRequestItem
	Images    []ReturnRequestImage
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ReturnRequestItem struct {
	ID              int64
	ReturnRequestID int64
	OrderItemID     int64 // ID của sản phẩm trong đơn hàng gốc
	Quantity        int
}

type ReturnRequestImage struct {
	ID              int64
	ReturnRequestID int64
	ImageURL        string
}
