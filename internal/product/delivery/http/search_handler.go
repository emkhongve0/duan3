// file: internal/product/delivery/http/search_handler.go

package http

import (
	"e-commerce-backend/internal/product"
	"e-commerce-backend/pkg/apperror"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	SearchUsecase product.SearchUsecaseInterface
}

// NewSearchHandler tạo một handler mới cho việc tìm kiếm.
func NewSearchHandler(uc product.SearchUsecaseInterface) *SearchHandler {
	return &SearchHandler{SearchUsecase: uc}
}

// SearchProducts godoc
// @Summary      Tìm kiếm sản phẩm (Nâng cao)
// @Description  Tìm kiếm sản phẩm với các bộ lọc và sắp xếp.
// @Tags         Products
// @Produce      json
// @Param        q query string false "Từ khóa tìm kiếm"
// @Param        page query int false "Số trang" default(1)
// @Param        limit query int false "Số lượng kết quả mỗi trang" default(10)
// @Param        min_price query number false "Giá thấp nhất"
// @Param        max_price query number false "Giá cao nhất"
// @Param        category_id query int false "ID của danh mục"
// @Param        sort_by query string false "Sắp xếp theo (newest, price_asc, price_desc)" Enums(newest, price_asc, price_desc)
// @Success      200 {array} product.ProductResponse
// @Failure      400 {object} apperror.AppError "Invalid query params"
// @Failure      500 {object} apperror.AppError "Internal server error"
// @Router       /products/search [get]
func (h *SearchHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")

	// Tạo struct filters để chứa tất cả các tham số
	var filters product.SearchFilters

	// Đọc và chuyển đổi các tham số từ URL
	filters.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	filters.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "10"))

	if minPriceStr := c.Query("min_price"); minPriceStr != "" {
		if minPrice, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
			filters.MinPrice = &minPrice
		}
	}
	if maxPriceStr := c.Query("max_price"); maxPriceStr != "" {
		if maxPrice, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
			filters.MaxPrice = &maxPrice
		}
	}
	if categoryIDStr := c.Query("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64); err == nil {
			filters.CategoryID = &categoryID
		}
	}
	// Gán giá trị mặc định và đọc giá trị từ query
	filters.SortBy = c.DefaultQuery("sort_by", "newest")

	// === PHẦN SỬA LỖI ===
	// Gọi usecase với query và struct filters đã được tạo
	products, err := h.SearchUsecase.SearchProducts(c.Request.Context(), query, filters)
	if err != nil {
		c.Error(err)
		return
	}

	var res []product.ProductResponse
	for _, p := range products {
		res = append(res, mapProductToResponse(&p))
	}

	c.JSON(http.StatusOK, res)
}

// GetSearchSuggestions godoc
// @Summary      Gợi ý tìm kiếm
// @Description  Lấy ra danh sách các gợi ý khi người dùng nhập vào ô tìm kiếm.
// @Tags         Products
// @Produce      json
// @Param        q query string true "Tiền tố tìm kiếm"
// @Success      200 {object} []string
// @Failure      400 {object} apperror.AppError "Query is empty"
// @Failure      500 {object} apperror.AppError "Internal server error"
// @Router       /products/suggestions [get]
func (h *SearchHandler) GetSearchSuggestions(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.Error(apperror.ErrInvalidRequest(nil))
		return
	}

	suggestions, err := h.SearchUsecase.GetSearchSuggestions(c.Request.Context(), query)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, suggestions)
}
