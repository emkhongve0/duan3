package cart

type UpdateItemRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

// AddToCartRequest là DTO cho request thêm sản phẩm vào giỏ.
type AddToCartRequest struct {
	ProductVariantID int64 `json:"product_variant_id" binding:"required"`
	Quantity         int   `json:"quantity" binding:"required,gt=0"`
}

// CartItemView là định dạng một sản phẩm trong giỏ hàng trả về cho client.
type CartItemView struct {
	ID                 int64   `json:"id"`
	ProductID          int64   `json:"product_id"`
	ProductVariantID   int64   `json:"variant_id"`
	ProductName        string  `json:"product_name"`
	VariantSKU         string  `json:"sku"`
	VariantImage       *string `json:"image_url,omitempty"`
	Quantity           int     `json:"quantity"`
	Price              float64 `json:"price"`    // Giá của một sản phẩm (đã tính sale nếu có)
	Subtotal           float64 `json:"subtotal"` // Thành tiền (Price * Quantity)
	IsFlashSale        bool    `json:"is_flash_sale"`
	FlashSaleProductID *int64  `json:"flash_sale_product_id,omitempty"`
}

// CartView là định dạng giỏ hàng hoàn chỉnh trả về cho client.
type CartView struct {
	ID          int64          `json:"id"`
	UserID      int64          `json:"user_id"`
	Items       []CartItemView `json:"items"`
	TotalAmount float64        `json:"total_amount"` // Tổng giá trị giỏ hàng
}
