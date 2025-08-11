package product

import (
	"context"
	"time"
)

type Category struct {
	ID       int64
	Name     string
	ParentID int64
}

// Product giờ là entity cha, chứa thông tin chung.
type Product struct {
	ID                int64
	Name              string
	Description       string
	Material          string
	UsageInstructions string
	Categories        []Category
	Variants          []ProductVariant // Một sản phẩm có nhiều biến thể
	Images            []ProductImage   // Một sản phẩm có nhiều hình ảnh
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ProductVariant chứa thông tin của từng biến thể.
type ProductVariant struct {
	ID            int64
	ProductID     int64
	SKU           string
	Color         string
	Size          string
	OriginalPrice float64
	SalePrice     float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ProductImage chứa URL của một hình ảnh.
type ProductImage struct {
	ID        int64
	ProductID int64
	ImageURL  string
	IsPrimary bool
}

// ProductRepository interface được chuyển vào đây.
type ProductRepository interface {
	Create(product *Product) error
	GetByID(id int64) (*Product, error)
	GetAll(limit, offset int) ([]Product, error)
	Update(product *Product) error
	Delete(id int64) error
	GetSuggestedProducts(productID int64, limit int) ([]Product, error)
	RecordProductView(ctx context.Context, userID, productID int64) error
	// === PHẦN THÊM MỚI ===
	Search(ctx context.Context, query string, filters SearchFilters) ([]Product, error)
	GetSuggestions(ctx context.Context, query string, limit int) ([]string, error)
	GetVariantByID(ctx context.Context, variantID int64) (*ProductVariant, error)
}
