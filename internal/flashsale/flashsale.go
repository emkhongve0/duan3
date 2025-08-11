package flashsale

import "time"

// FlashSale ánh xạ bảng flash_sales.
type FlashSale struct {
	ID        int64
	Name      string
	StartTime time.Time
	EndTime   time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// FlashSaleProduct ánh xạ bảng flash_sale_products.
type FlashSaleProduct struct {
	ID               int64
	FlashSaleID      int64
	ProductVariantID int64
	SalePrice        float64
	Quantity         int
	SoldQuantity     int
}
