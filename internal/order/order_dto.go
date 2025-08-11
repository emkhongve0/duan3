package order

import "time"

type CreateOrderRequest struct {
	ShippingAddress string  `json:"shipping_address" binding:"required"`
	VoucherCode     *string `json:"voucher_code,omitempty"`
	// --- THÊM MỚI: Trường Honeypot ---
	// Trường này sẽ được ẩn ở phía frontend. Nếu nó có giá trị, đó là bot.
	ConfirmEmail string `json:"confirm_email,omitempty"`
}

// OrderItemResponse là DTO cho một sản phẩm trong đơn hàng.
type OrderItemResponse struct {
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"` // Sẽ lấy từ join
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

// OrderResponse là DTO cho một đơn hàng hoàn chỉnh.
type OrderResponse struct {
	ID                 int64               `json:"id"`
	OrderCode          string              `json:"order_code"`
	UserID             int64               `json:"user_id"`
	SubTotal           float64             `json:"sub_total"`
	DiscountAmount     float64             `json:"discount_amount"`
	TotalAmount        float64             `json:"total_amount"`
	AppliedVoucherCode *string             `json:"applied_voucher_code,omitempty"`
	Status             string              `json:"status"`
	ShippingAddress    string              `json:"shipping_address"`
	Items              []OrderItemResponse `json:"items"`
	CreatedAt          time.Time           `json:"created_at"`
	CancelReason       *string             `json:"cancel_reason,omitempty"`
	CancelledAt        *time.Time          `json:"cancelled_at,omitempty"`
}

// --- CÁC DTO MỚI CHO TÍNH NĂNG TRA CỨU ---

// TrackOrderRequest là DTO cho yêu cầu tra cứu đơn hàng từ người dùng.
type TrackOrderRequest struct {
	OrderCode    string `json:"order_code" binding:"required"`
	EmailOrPhone string `json:"email_or_phone" binding:"required"` // Dùng chung cho email hoặc SĐT
	OTP          string `json:"otp,omitempty"`
}

// OrderTimelineEvent đại diện cho một mốc thời gian trong quá trình xử lý đơn hàng.
type OrderTimelineEvent struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Notes     string    `json:"notes,omitempty"`
}

// ShippingInfo chứa thông tin vận chuyển (dữ liệu giả).
type ShippingInfo struct {
	Provider          string    `json:"provider"`           // Tên đơn vị vận chuyển
	TrackingCode      string    `json:"tracking_code"`      // Mã vận đơn
	EstimatedDelivery time.Time `json:"estimated_delivery"` // Ngày dự kiến giao
}

// OrderPublicView là DTO hiển thị thông tin công khai của đơn hàng sau khi tra cứu.
// Nó sẽ ẩn các thông tin nhạy cảm.
type OrderPublicView struct {
	OrderCode       string               `json:"order_code"`
	Status          string               `json:"status"`
	ShippingDetails ShippingInfo         `json:"shipping_details"`
	Timeline        []OrderTimelineEvent `json:"timeline"`
	TotalAmount     float64              `json:"total_amount"` // Vẫn hiển thị tổng tiền
	Items           []OrderItemResponse  `json:"items"`        // Hiển thị sản phẩm
}

// CancelOrderRequest chứa lý do hủy đơn từ người dùng.
type CancelOrderRequest struct {
	Reason string `json:"reason" binding:"required,max=255"`
}

// --- DTO MỚI CHO TÍNH NĂNG TRẢ HÀNG ---

// ReturnItemRequest đại diện cho một sản phẩm người dùng muốn trả.
type ReturnItemRequest struct {
	OrderItemID int64 `json:"order_item_id" binding:"required"` // ID của item trong đơn hàng gốc
	Quantity    int   `json:"quantity" binding:"required,gt=0"`
}

// CreateReturnRequest là DTO cho yêu cầu trả hàng từ người dùng.
type CreateReturnRequest struct {
	Reason    string              `json:"reason" binding:"required"`
	Items     []ReturnItemRequest `json:"items" binding:"required,min=1,dive"`
	ImageURLs []string            `json:"image_urls" binding:"omitempty,dive,url"`
}
