package category

import (
	"e-commerce-backend/pkg/apperror"
)

// Sửa lại tất cả các lời gọi từ NewAppError thành NewError
var (
	ErrCategoryNotFound     = apperror.NewError(404, "category not found", nil)
	ErrCategoryExists       = apperror.NewError(409, "category with this name already exists", nil)
	ErrCannotCreateCategory = apperror.NewError(500, "cannot create category", nil)
	ErrCannotListCategories = apperror.NewError(500, "cannot list categories", nil)
	ErrCannotUpdateCategory = apperror.NewError(500, "cannot update category", nil)
	ErrCannotDeleteCategory = apperror.NewError(500, "cannot delete category", nil)
)
