package product

import "context"

// DTO cho một biến thể khi tạo hoặc cập nhật sản phẩm.
type VariantRequest struct {
	SKU           string  `json:"sku" binding:"required"`
	Color         string  `json:"color"`
	Size          string  `json:"size"`
	OriginalPrice float64 `json:"original_price" binding:"required,gt=0"`
	SalePrice     float64 `json:"sale_price" binding:"required,gte=0"`
}

// DTO cho một hình ảnh khi tạo hoặc cập nhật sản phẩm.
type ImageRequest struct {
	ImageURL  string `json:"image_url" binding:"required,url"`
	IsPrimary bool   `json:"is_primary"`
}

// DTO cho yêu cầu tạo sản phẩm hoàn chỉnh.
type CreateProductRequest struct {
	Name              string           `json:"name" binding:"required"`
	Description       string           `json:"description"`
	Material          string           `json:"material"`
	SellerID          int64            `json:"-"`
	UsageInstructions string           `json:"usage_instructions"`
	Variants          []VariantRequest `json:"variants" binding:"required,min=1,dive"`
	Images            []ImageRequest   `json:"images" binding:"required,min=1,dive"`
}

// DTO cho yêu cầu cập nhật sản phẩm hoàn chỉnh.
type UpdateProductRequest struct {
	Name              string           `json:"name" binding:"required"`
	Description       string           `json:"description"`
	Material          string           `json:"material"`
	UsageInstructions string           `json:"usage_instructions"`
	Variants          []VariantRequest `json:"variants" binding:"required,min=1,dive"`
	Images            []ImageRequest   `json:"images" binding:"required,min=1,dive"`
}

// --- DTOs cho Response ---

type VariantResponse struct {
	ID                 int64   `json:"id"`
	SKU                string  `json:"sku"`
	Color              string  `json:"color"`
	Size               string  `json:"size"`
	OriginalPrice      float64 `json:"original_price"`
	SalePrice          float64 `json:"sale_price"`
	DiscountPercentage int     `json:"discount_percentage"`
}

type ImageResponse struct {
	ImageURL  string `json:"image_url"`
	IsPrimary bool   `json:"is_primary"`
}

// DTO cho phản hồi chi tiết sản phẩm.
type ProductResponse struct {
	ID                int64             `json:"id"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	Material          string            `json:"material"`
	UsageInstructions string            `json:"usage_instructions"`
	Variants          []VariantResponse `json:"variants"`
	Images            []ImageResponse   `json:"images"`
}

// === PHẦN THÊM MỚI: Struct cho bộ lọc ===
type SearchFilters struct {
	Page       int
	Limit      int
	MinPrice   *float64 // Dùng con trỏ để biết được param có được cung cấp hay không
	MaxPrice   *float64
	CategoryID *int64
	SortBy     string // Ví dụ: "price_asc", "price_desc", "newest"
}

// --- Interface cho Usecase ---
type ProductUsecaseInterface interface {
	CreateProduct(req CreateProductRequest) (*Product, error)
	GetProductDetails(ctx context.Context, id int64) (*Product, error)
	ListProducts(ctx context.Context, limit, offset int) ([]Product, error)
	UpdateProduct(ctx context.Context, id int64, req UpdateProductRequest) (*Product, error)
	DeleteProduct(ctx context.Context, id int64) error
	GetSuggestedProducts(productID int64) ([]Product, error)
	RecordProductView(ctx context.Context, userID, productID int64) error
}

// SearchUsecaseInterface định nghĩa logic nghiệp vụ cho chức năng tìm kiếm.
type SearchUsecaseInterface interface {
	SearchProducts(ctx context.Context, query string, filters SearchFilters) ([]Product, error)
	GetSearchSuggestions(ctx context.Context, query string) ([]string, error)
}
