// file: internal/category/repository/postgres/category_repository.go

package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/category"
	"fmt"
	"time"
)

type PostgresCategoryRepository struct {
	DB *sql.DB
}

// NewPostgresCategoryRepository tạo một instance mới của CategoryRepository.
func NewPostgresCategoryRepository(db *sql.DB) category.RepositoryInterface {
	return &PostgresCategoryRepository{DB: db}
}

// Create chèn một danh mục mới vào CSDL.
func (r *PostgresCategoryRepository) Create(ctx context.Context, cat *category.Category) error {
	query := `INSERT INTO categories (name, description, created_at, updated_at)
			   VALUES ($1, $2, $3, $4)
			   RETURNING id`

	cat.CreatedAt = time.Now()
	cat.UpdatedAt = time.Now()

	err := r.DB.QueryRowContext(ctx, query, cat.Name, cat.Description, cat.CreatedAt, cat.UpdatedAt).Scan(&cat.ID)
	if err != nil {
		return fmt.Errorf("không thể tạo danh mục: %w", err)
	}
	return nil
}

// GetByID lấy một danh mục bằng ID.
func (r *PostgresCategoryRepository) GetByID(ctx context.Context, id int64) (*category.Category, error) {
	query := `SELECT id, name, description, created_at, updated_at
			   FROM categories
			   WHERE id = $1`

	var cat category.Category
	err := r.DB.QueryRowContext(ctx, query, id).Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt, &cat.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, category.ErrCategoryNotFound
		}
		return nil, fmt.Errorf("không thể lấy danh mục bằng ID: %w", err)
	}
	return &cat, nil
}

// GetByName lấy một danh mục bằng Tên.
func (r *PostgresCategoryRepository) GetByName(ctx context.Context, name string) (*category.Category, error) {
	query := `SELECT id, name, description, created_at, updated_at
			   FROM categories
			   WHERE name = $1`

	var cat category.Category
	err := r.DB.QueryRowContext(ctx, query, name).Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt, &cat.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Trả về nil, nil nếu không tìm thấy để usecase có thể xử lý
		}
		return nil, fmt.Errorf("không thể lấy danh mục bằng tên: %w", err)
	}
	return &cat, nil
}

// GetAll lấy tất cả các danh mục.
func (r *PostgresCategoryRepository) GetAll(ctx context.Context) ([]category.Category, error) {
	query := `SELECT id, name, description, created_at, updated_at
			   FROM categories
			   ORDER BY created_at DESC`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("không thể lấy danh sách danh mục: %w", err)
	}
	defer rows.Close()

	var categories []category.Category
	for rows.Next() {
		var cat category.Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt, &cat.UpdatedAt); err != nil {
			return nil, fmt.Errorf("lỗi khi đọc dữ liệu danh mục: %w", err)
		}
		categories = append(categories, cat)
	}
	return categories, nil
}

// Update cập nhật thông tin một danh mục.
func (r *PostgresCategoryRepository) Update(ctx context.Context, cat *category.Category) error {
	query := `UPDATE categories
			   SET name = $1, description = $2, updated_at = $3
			   WHERE id = $4`

	cat.UpdatedAt = time.Now()
	res, err := r.DB.ExecContext(ctx, query, cat.Name, cat.Description, cat.UpdatedAt, cat.ID)
	if err != nil {
		return fmt.Errorf("không thể cập nhật danh mục: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("không thể lấy số dòng bị ảnh hưởng: %w", err)
	}
	if rowsAffected == 0 {
		return category.ErrCategoryNotFound
	}

	return nil
}

// Delete xóa một danh mục khỏi CSDL.
func (r *PostgresCategoryRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM categories WHERE id = $1`

	res, err := r.DB.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("không thể xóa danh mục: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("không thể lấy số dòng bị ảnh hưởng: %w", err)
	}
	if rowsAffected == 0 {
		return category.ErrCategoryNotFound
	}

	return nil
}
