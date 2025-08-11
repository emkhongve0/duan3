package voucher

import "time"

// --- DTOs cho Admin ---

// CreateVoucherRequest là dữ liệu admin gửi lên để tạo voucher.
type CreateVoucherRequest struct {
	Code          string      `json:"code,omitempty" binding:"omitempty,alphanum,uppercase,min=4,max=50"`
	Type          VoucherType `json:"type" binding:"required,oneof=fixed_amount percentage"`
	Value         float64     `json:"value" binding:"required,gt=0"`
	MinOrderValue float64     `json:"min_order_value" binding:"gte=0"`
	MaxDiscount   float64     `json:"max_discount" binding:"gte=0"`
	Quantity      int         `json:"quantity" binding:"required,gt=0"`
	StartTime     time.Time   `json:"start_time" binding:"required"`
	EndTime       time.Time   `json:"end_time" binding:"required,gtfield=StartTime"`
	Description   string      `json:"description" binding:"required"`
	ApplyTo       ApplyType   `json:"apply_to" binding:"required,oneof=all specific_products specific_categories"`
	ProductIDs    []int64     `json:"product_ids,omitempty"` // Chỉ cần thiết nếu ApplyTo = specific_products
	CategoryIDs   []int64     `json:"category_ids,omitempty"`
	AutoGenerate  bool        `json:"auto_generate"`
	CodePrefix    string      `json:"code_prefix,omitempty"` // Tiền tố cho mã, ví dụ "SALE", "TET"
	CodeLength    int         `json:"code_length,omitempty"`
}

// UpdateVoucherRequest là dữ liệu admin gửi lên để cập nhật toàn bộ thông tin voucher.
type UpdateVoucherRequest struct {
	Type          VoucherType `json:"type" binding:"required,oneof=fixed_amount percentage"`
	Value         float64     `json:"value" binding:"required,gt=0"`
	MinOrderValue float64     `json:"min_order_value" binding:"gte=0"`
	MaxDiscount   float64     `json:"max_discount" binding:"gte=0"`
	Quantity      int         `json:"quantity" binding:"required,gt=0"`
	StartTime     time.Time   `json:"start_time" binding:"required"`
	EndTime       time.Time   `json:"end_time" binding:"required,gtfield=StartTime"`
	Description   string      `json:"description" binding:"required"`
	IsActive      bool        `json:"is_active"`
	ApplyTo       ApplyType   `json:"apply_to" binding:"required,oneof=all specific_products specific_categories"`
	ProductIDs    []int64     `json:"product_ids,omitempty"`
	CategoryIDs   []int64     `json:"category_ids,omitempty"`
}

type BulkCreateVoucherRequest struct {
	// Các thông tin chung cho tất cả voucher sẽ được tạo
	Type          VoucherType `json:"type" binding:"required,oneof=fixed_amount percentage"`
	Value         float64     `json:"value" binding:"required,gt=0"`
	MinOrderValue float64     `json:"min_order_value" binding:"gte=0"`
	Quantity      int         `json:"quantity" binding:"required,gt=0"` // Số lượt dùng cho MỖI voucher
	StartTime     time.Time   `json:"start_time" binding:"required"`
	EndTime       time.Time   `json:"end_time" binding:"required,gtfield=StartTime"`
	Description   string      `json:"description" binding:"required"`
	ApplyTo       ApplyType   `json:"apply_to" binding:"required,oneof=all specific_products specific_categories"`
	ProductIDs    []int64     `json:"product_ids,omitempty"`
	CategoryIDs   []int64     `json:"category_ids,omitempty"`

	// Thông tin để sinh mã hàng loạt
	NumberOfVouchers int    `json:"number_of_vouchers" binding:"required,gt=0"` // Số lượng voucher cần tạo
	CodePrefix       string `json:"code_prefix,omitempty"`                      // Tiền tố chung
	CodeLength       int    `json:"code_length,omitempty"`                      // Độ dài phần ngẫu nhiên
}

// BulkCreateVoucherResponse là kết quả trả về sau khi tạo hàng loạt.
type BulkCreateVoucherResponse struct {
	SuccessfulCreations int      `json:"successful_creations"`
	FailedCreations     int      `json:"failed_creations"`
	GeneratedCodes      []string `json:"generated_codes,omitempty"` // Danh sách các mã đã tạo thành công
}

// VoucherPublicView là phiên bản rút gọn của voucher để hiển thị cho người dùng.
type VoucherPublicView struct {
	Code          string      `json:"code"`
	Value         float64     `json:"value"`
	Type          VoucherType `json:"type"`
	Description   string      `json:"description"`
	MinOrderValue float64     `json:"min_order_value"`
	EndTime       time.Time   `json:"end_time"`
}

// --- DTOs cho Client ---

// ApplyVoucherRequest là mã voucher người dùng gửi lên.
type ApplyVoucherRequest struct {
	Code string `json:"code" binding:"required"`
}

// ApplyVoucherResponse là kết quả trả về sau khi áp dụng voucher.
type ApplyVoucherResponse struct {
	OriginalTotal float64 `json:"original_total"`
	Discount      float64 `json:"discount"`
	FinalTotal    float64 `json:"final_total"`
	VoucherCode   string  `json:"voucher_code"`
	IsValid       bool    `json:"is_valid"`
	Message       string  `json:"message"`
}

// UpdateVoucherStatusRequest là dữ liệu admin gửi lên để thay đổi trạng thái voucher.
type UpdateVoucherStatusRequest struct {
	IsActive bool `json:"is_active"`
}
