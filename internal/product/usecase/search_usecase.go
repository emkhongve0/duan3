// file: internal/product/usecase/search_usecase.go

package usecase

import (
	"context"
	"e-commerce-backend/internal/product"
)

type SearchUsecase struct {
	productRepo product.ProductRepository
}

// NewSearchUsecase tạo một instance mới của SearchUsecase.
func NewSearchUsecase(repo product.ProductRepository) product.SearchUsecaseInterface {
	return &SearchUsecase{productRepo: repo}
}

// SearchProducts thực hiện tìm kiếm sản phẩm.
func (uc *SearchUsecase) SearchProducts(ctx context.Context, query string, filters product.SearchFilters) ([]product.Product, error) {
	// Validation và đặt giá trị mặc định cho phân trang
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.Limit <= 0 {
		filters.Limit = 10
	}

	// === PHẦN SỬA LỖI ===
	// Thay vì truyền page và limit, chúng ta truyền cả struct filters
	products, err := uc.productRepo.Search(ctx, query, filters)
	if err != nil {
		return nil, product.ErrCannotListProducts
	}

	return products, nil
}

// GetSearchSuggestions lấy các gợi ý tìm kiếm.
func (uc *SearchUsecase) GetSearchSuggestions(ctx context.Context, query string) ([]string, error) {
	const suggestionLimit = 10 // Giới hạn số lượng gợi ý trả về

	suggestions, err := uc.productRepo.GetSuggestions(ctx, query, suggestionLimit)
	if err != nil {
		return nil, product.ErrCannotListProducts // Sử dụng lại lỗi
	}

	return suggestions, nil
}
