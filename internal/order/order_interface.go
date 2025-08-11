package order

import (
	"context"
	"e-commerce-backend/internal/voucher"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// ListUserOrdersFilter là struct chứa các tham số lọc.
type ListUserOrdersFilter struct { // <<< THÊM MỚI
	Status *string
	From   *time.Time
	To     *time.Time
}

// OrderRepository định nghĩa interface cho CSDL.
type OrderRepository interface {
	// Trả lại hàm Create về dạng gốc, không cần transaction
	Create(order *Order, voucher *voucher.Voucher) error
	GetByUserID(ctx context.Context, userID int64, filter ListUserOrdersFilter) ([]Order, error)
	GetByCodeAndEmail(ctx context.Context, orderCode, email string) (*Order, error)
	GetStatusHistory(ctx context.Context, orderID int64) ([]OrderStatusHistory, error)
	GetByID(ctx context.Context, id int64) (*Order, error)
	UpdateStatus(ctx context.Context, orderID int64, status string, reason *string) error
	CreateReturnRequest(ctx context.Context, req *ReturnRequest) error
}

// OrderUsecaseInterface định nghĩa interface cho logic nghiệp vụ.
type OrderUsecaseInterface interface {
	// Giữ nguyên context
	CreateOrderFromCart(ctx context.Context, userID int64, req CreateOrderRequest) (*Order, error)
	ListUserOrders(ctx context.Context, userID int64, filter ListUserOrdersFilter) ([]Order, error)
	RequestTrackingOTP(ctx context.Context, req TrackOrderRequest) error
	TrackOrderPublic(ctx context.Context, req TrackOrderRequest) (*OrderPublicView, error)
	CancelOrder(ctx context.Context, userID, orderID int64, reason string) error
	RepeatOrder(ctx context.Context, userID, orderID int64) error
	CreateReturnRequest(ctx context.Context, userID, orderID int64, req CreateReturnRequest) (*ReturnRequest, error)
	GenerateInvoice(ctx context.Context, userID, orderID int64) (*gofpdf.Fpdf, error)
}
