package flashsale

import "time"

// --- Admin DTOs ---
type CreateFlashSaleRequest struct {
	Name      string    `json:"name" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required,gtfield=StartTime"`
}

type AddProductRequest struct {
	ProductVariantID int64   `json:"product_variant_id" binding:"required"`
	SalePrice        float64 `json:"sale_price" binding:"required,gt=0"`
	Quantity         int     `json:"quantity" binding:"required,gt=0"`
}

// --- Client DTOs ---
type FlashSaleProductView struct {
	FlashSaleProductID int64   `json:"id"`
	VariantID          int64   `json:"variant_id"`
	ProductName        string  `json:"product_name"`
	VariantSKU         string  `json:"sku"`
	VariantImage       *string `json:"image_url,omitempty"`
	OriginalPrice      float64 `json:"original_price"`
	SalePrice          float64 `json:"sale_price"`
	Quantity           int     `json:"quantity"`
	SoldQuantity       int     `json:"sold_quantity"`
}

type FlashSaleView struct {
	ID        int64                  `json:"id"`
	Name      string                 `json:"name"`
	StartTime time.Time              `json:"start_time"`
	EndTime   time.Time              `json:"end_time"`
	Products  []FlashSaleProductView `json:"products"`
}
