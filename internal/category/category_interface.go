package category

import "context"

// UsecaseInterface định nghĩa các logic nghiệp vụ cho category.
type UsecaseInterface interface {
	Create(ctx context.Context, req CreateCategoryRequest) (*Category, error)
	GetByID(ctx context.Context, id int64) (*Category, error)
	GetAll(ctx context.Context) ([]Category, error)
	Update(ctx context.Context, id int64, req UpdateCategoryRequest) (*Category, error)
	Delete(ctx context.Context, id int64) error
}

// RepositoryInterface định nghĩa các phương thức truy vấn CSDL cho category.
type RepositoryInterface interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id int64) (*Category, error)
	GetByName(ctx context.Context, name string) (*Category, error)
	GetAll(ctx context.Context) ([]Category, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id int64) error
}
