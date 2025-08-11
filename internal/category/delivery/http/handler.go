// file: internal/category/delivery/http/handler.go

package http

import (
	"e-commerce-backend/internal/category"
	"e-commerce-backend/pkg/apperror"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CategoryHandler xử lý các request HTTP liên quan đến category.
type CategoryHandler struct {
	uc category.UsecaseInterface
}

// NewCategoryHandler tạo một instance mới của CategoryHandler.
func NewCategoryHandler(uc category.UsecaseInterface) *CategoryHandler {
	return &CategoryHandler{uc: uc}
}

// mapToResponse chuyển đổi một đối tượng Category sang CategoryResponse.
func mapToResponse(cat *category.Category) category.CategoryResponse {
	return category.CategoryResponse{
		ID:          cat.ID,
		Name:        cat.Name,
		Description: cat.Description,
	}
}

// CreateCategory godoc
// @Summary      Tạo danh mục mới
// @Description  Tạo một danh mục sản phẩm mới (Yêu cầu quyền Admin).
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Param        category body category.CreateCategoryRequest true "Thông tin danh mục"
// @Success      201 {object} category.CategoryResponse
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền Admin"
// @Failure      409 {object} apperror.AppError "Danh mục đã tồn tại"
// @Router       /categories [post]
func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req category.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	cat, err := h.uc.Create(c.Request.Context(), req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, mapToResponse(cat))
}

// ListCategories godoc
// @Summary      Lấy danh sách danh mục
// @Description  Lấy tất cả các danh mục sản phẩm.
// @Tags         Categories
// @Produce      json
// @Success      200 {array} category.CategoryResponse
// @Failure      500 {object} apperror.AppError "Lỗi máy chủ"
// @Router       /categories [get]
func (h *CategoryHandler) ListCategories(c *gin.Context) {
	cats, err := h.uc.GetAll(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}

	var res []category.CategoryResponse
	for _, cat := range cats {
		res = append(res, mapToResponse(&cat))
	}

	c.JSON(http.StatusOK, res)
}

// GetCategory godoc
// @Summary      Lấy chi tiết danh mục
// @Description  Lấy thông tin chi tiết của một danh mục bằng ID.
// @Tags         Categories
// @Produce      json
// @Param        id path int true "Category ID"
// @Success      200 {object} category.CategoryResponse
// @Failure      404 {object} apperror.AppError "Không tìm thấy danh mục"
// @Router       /categories/{id} [get]
func (h *CategoryHandler) GetCategory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	cat, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, mapToResponse(cat))
}

// UpdateCategory godoc
// @Summary      Cập nhật danh mục
// @Description  Cập nhật thông tin một danh mục (Yêu cầu quyền Admin).
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Param        id path int true "Category ID"
// @Param        category body category.UpdateCategoryRequest true "Thông tin cập nhật"
// @Success      200 {object} category.CategoryResponse
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền Admin"
// @Failure      404 {object} apperror.AppError "Không tìm thấy danh mục"
// @Router       /categories/{id} [put]
func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	var req category.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	cat, err := h.uc.Update(c.Request.Context(), id, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, mapToResponse(cat))
}

// DeleteCategory godoc
// @Summary      Xóa danh mục
// @Description  Xóa một danh mục (Yêu cầu quyền Admin).
// @Tags         Categories
// @Param        id path int true "Category ID"
// @Success      204 "No Content"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền Admin"
// @Failure      404 {object} apperror.AppError "Không tìm thấy danh mục"
// @Router       /categories/{id} [delete]
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}

	c.AbortWithStatus(http.StatusNoContent)
}
