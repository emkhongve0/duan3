package category

// CreateCategoryRequest chứa dữ liệu cần thiết để tạo một danh mục mới.
type CreateCategoryRequest struct {
	Name        string  `json:"name" binding:"required,max=255"`
	Description *string `json:"description"`
}

// UpdateCategoryRequest chứa dữ liệu để cập nhật một danh mục.
type UpdateCategoryRequest struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// CategoryResponse là định dạng trả về cho client.
type CategoryResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}
