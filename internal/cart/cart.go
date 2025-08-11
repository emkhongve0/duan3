package cart

import (
	"e-commerce-backend/internal/product"
	"time"
)

type Cart struct {
	ID        int64
	UserID    int64
	Items     []CartItem
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CartItem struct {
	ID               int64
	CartID           int64
	ProductVariantID int64
	Quantity         int
	// Nhúng thông tin biến thể và sản phẩm cha để hiển thị
	Variant            product.ProductVariant
	Product            product.Product
	CreatedAt          time.Time
	UpdatedAt          time.Time
	FlashSaleProductID *int64
}
