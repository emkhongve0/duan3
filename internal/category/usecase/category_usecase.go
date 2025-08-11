// file: internal/category/usecase/category_usecase.go

package usecase

import (
	"context"
	"e-commerce-backend/internal/category"
)

// CategoryUsecase triển khai logic nghiệp vụ cho category.
type CategoryUsecase struct {
	repo category.RepositoryInterface
}

// NewCategoryUsecase tạo một instance mới của CategoryUsecase.
func NewCategoryUsecase(r category.RepositoryInterface) category.UsecaseInterface {
	return &CategoryUsecase{repo: r}
}

// Create xử lý việc tạo một danh mục mới.
func (uc *CategoryUsecase) Create(ctx context.Context, req category.CreateCategoryRequest) (*category.Category, error) {
	// 1. Kiểm tra xem danh mục có tên này đã tồn tại chưa để tránh trùng lặp.
	existing, err := uc.repo.GetByName(ctx, req.Name)
	if err != nil {
		return nil, category.ErrCannotCreateCategory
	}
	if existing != nil {
		return nil, category.ErrCategoryExists
	}

	// 2. Tạo đối tượng category mới từ request.
	newCat := &category.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	// 3. Gọi repository để lưu vào CSDL.
	if err := uc.repo.Create(ctx, newCat); err != nil {
		return nil, category.ErrCannotCreateCategory
	}

	return newCat, nil
}

// GetByID xử lý việc lấy thông tin chi tiết một danh mục.
func (uc *CategoryUsecase) GetByID(ctx context.Context, id int64) (*category.Category, error) {
	cat, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		// ErrCategoryNotFound đã được xử lý ở tầng repository, nên chỉ cần trả về.
		return nil, err
	}
	return cat, nil
}

// GetAll xử lý việc lấy danh sách tất cả các danh mục.
func (uc *CategoryUsecase) GetAll(ctx context.Context) ([]category.Category, error) {
	cats, err := uc.repo.GetAll(ctx)
	if err != nil {
		return nil, category.ErrCannotListCategories
	}
	return cats, nil
}

// Update xử lý việc cập nhật một danh mục.
func (uc *CategoryUsecase) Update(ctx context.Context, id int64, req category.UpdateCategoryRequest) (*category.Category, error) {
	// 1. Lấy danh mục hiện tại để đảm bảo nó tồn tại.
	catToUpdate, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 2. Cập nhật các trường nếu chúng được cung cấp trong request.
	if req.Name != "" {
		// Kiểm tra tên mới có bị trùng với một danh mục khác không.
		existing, err := uc.repo.GetByName(ctx, req.Name)
		if err != nil {
			return nil, category.ErrCannotUpdateCategory
		}
		// Chỉ báo lỗi nếu tên mới trùng với một danh mục có ID khác.
		if existing != nil && existing.ID != id {
			return nil, category.ErrCategoryExists
		}
		catToUpdate.Name = req.Name
	}
	if req.Description != nil {
		catToUpdate.Description = req.Description
	}

	// 3. Gọi repository để lưu thay đổi.
	if err := uc.repo.Update(ctx, catToUpdate); err != nil {
		return nil, category.ErrCannotUpdateCategory
	}

	return catToUpdate, nil
}

// Delete xử lý việc xóa một danh mục.
func (uc *CategoryUsecase) Delete(ctx context.Context, id int64) error {
	// Kiểm tra sự tồn tại trước khi xóa.
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Gọi repository để xóa.
	if err := uc.repo.Delete(ctx, id); err != nil {
		return category.ErrCannotDeleteCategory
	}

	return nil
}
