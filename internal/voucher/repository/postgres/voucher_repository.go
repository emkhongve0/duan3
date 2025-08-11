// file: internal/voucher/repository/postgres/voucher_repository.go

package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/voucher"
	"errors"
	"fmt"
	"strings"
	"time"
)

type PostgresVoucherRepository struct {
	DB *sql.DB
}

// NewPostgresVoucherRepository tạo một instance mới của VoucherRepository.
func NewPostgresVoucherRepository(db *sql.DB) voucher.RepositoryInterface {
	return &PostgresVoucherRepository{DB: db}
}

// Create chèn một voucher mới vào CSDL.
func (r *PostgresVoucherRepository) Create(ctx context.Context, v *voucher.Voucher) error {
	// Bắt đầu một transaction
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("không thể bắt đầu transaction")
	}
	// Đảm bảo rollback nếu có lỗi
	defer tx.Rollback()

	// --- LOGIC MỚI: Thêm cột `apply_to` ---
	query := `INSERT INTO vouchers (code, type, value, min_order_value, max_discount, quantity, start_time, end_time, apply_to, description, created_at, updated_at)
			   VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			   RETURNING id, created_at, updated_at, is_active`

	now := time.Now()
	err = tx.QueryRowContext(ctx, query,
		v.Code, v.Type, v.Value, v.MinOrderValue, v.MaxDiscount, v.Quantity, v.StartTime, v.EndTime, v.ApplyTo, v.Description, now, now,
	).Scan(&v.ID, &v.CreatedAt, &v.UpdatedAt, &v.IsActive)

	if err != nil {
		return fmt.Errorf("không thể tạo voucher: %w", err)
	}

	// --- LOGIC MỚI: Lưu các sản phẩm/danh mục được áp dụng ---
	if v.ApplyTo == voucher.ApplyToSpecificProducts && len(v.ProductIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO voucher_products (voucher_id, product_id) VALUES ($1, $2)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, pid := range v.ProductIDs {
			if _, err := stmt.ExecContext(ctx, v.ID, pid); err != nil {
				return err
			}
		}
	} else if v.ApplyTo == voucher.ApplyToSpecificCategories && len(v.CategoryIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO voucher_categories (voucher_id, category_id) VALUES ($1, $2)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, cid := range v.CategoryIDs {
			if _, err := stmt.ExecContext(ctx, v.ID, cid); err != nil {
				return err
			}
		}
	}

	// Nếu mọi thứ thành công, commit transaction
	return tx.Commit()
}

// GetByCode lấy thông tin chi tiết của một voucher bằng mã của nó.
func (r *PostgresVoucherRepository) GetByCode(ctx context.Context, code string) (*voucher.Voucher, error) {
	query := `SELECT id, code, type, value, min_order_value, max_discount, quantity, used_quantity, start_time, end_time, is_active, apply_to, description
			   FROM vouchers
			   WHERE code = $1`

	var v voucher.Voucher
	err := r.DB.QueryRowContext(ctx, query, code).Scan(
		&v.ID, &v.Code, &v.Type, &v.Value, &v.MinOrderValue, &v.MaxDiscount, &v.Quantity, &v.UsedQuantity, &v.StartTime, &v.EndTime, &v.IsActive, &v.ApplyTo,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Nhất quán: trả về (nil, nil) khi không tìm thấy
		}
		return nil, err
	}

	// --- LOGIC MỚI: Lấy danh sách ID sản phẩm/danh mục áp dụng ---
	if v.ApplyTo == voucher.ApplyToSpecificProducts {
		rows, err := r.DB.QueryContext(ctx, "SELECT product_id FROM voucher_products WHERE voucher_id = $1", v.ID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var pid int64
			if err := rows.Scan(&pid); err != nil {
				return nil, err
			}
			v.ProductIDs = append(v.ProductIDs, pid)
		}
	} else if v.ApplyTo == voucher.ApplyToSpecificCategories {
		// Tương tự cho categories
	}

	return &v, nil
}

// FindAllAvailableForUser tìm tất cả voucher mà một người dùng có thể sử dụng.
func (r *PostgresVoucherRepository) FindAllAvailableForUser(ctx context.Context, userID int64, now time.Time) ([]voucher.Voucher, error) {
	// Câu lệnh SQL này loại trừ các voucher:
	// - Không active
	// - Hết hạn hoặc chưa bắt đầu
	// - Hết lượt sử dụng
	// - User đã dùng rồi (dùng LEFT JOIN)
	query := `
		SELECT
			v.id, v.code, v.type, v.value, v.min_order_value, v.description, v.end_time
		FROM
			vouchers v
		LEFT JOIN
			user_vouchers uv ON v.id = uv.voucher_id AND uv.user_id = $1
		WHERE
			v.is_active = TRUE
			AND v.start_time <= $2 AND v.end_time > $2
			AND v.quantity > v.used_quantity
			AND uv.user_id IS NULL`

	rows, err := r.DB.QueryContext(ctx, query, userID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vouchers []voucher.Voucher
	for rows.Next() {
		var v voucher.Voucher
		if err := rows.Scan(&v.ID, &v.Code, &v.Type, &v.Value, &v.MinOrderValue, &v.Description, &v.EndTime); err != nil {
			return nil, err
		}
		vouchers = append(vouchers, v)
	}

	return vouchers, nil
}

// HasUserUsedVoucher kiểm tra xem người dùng đã sử dụng voucher này chưa.
func (r *PostgresVoucherRepository) HasUserUsedVoucher(ctx context.Context, userID int64, voucherID int64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM user_vouchers WHERE user_id = $1 AND voucher_id = $2)"
	var exists bool
	err := r.DB.QueryRowContext(ctx, query, userID, voucherID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// Giả định bạn có bảng `product_categories`
func (r *PostgresVoucherRepository) GetProductCategories(ctx context.Context, productIDs []int64) (map[int64][]int64, error) {
	if len(productIDs) == 0 {
		return make(map[int64][]int64), nil
	}

	// Tạo placeholder: ($1, $2, $3, ...)
	placeholders := make([]string, len(productIDs))
	args := make([]interface{}, len(productIDs))
	for i, id := range productIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf("SELECT product_id, category_id FROM product_categories WHERE product_id IN (%s)", strings.Join(placeholders, ","))

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64][]int64)
	for rows.Next() {
		var pid, cid int64
		if err := rows.Scan(&pid, &cid); err != nil {
			return nil, err
		}
		result[pid] = append(result[pid], cid)
	}

	return result, nil
}

// IncrementUsage tăng số lượng đã sử dụng của voucher lên một.
func (r *PostgresVoucherRepository) IncrementUsage(tx *sql.Tx, id int64) error {
	// Câu lệnh SQL "nguyên tử", đảm bảo không bán quá số lượng
	query := `UPDATE vouchers
			   SET used_quantity = used_quantity + 1, updated_at = NOW()
			   WHERE id = $1 AND quantity > used_quantity`

	res, err := tx.Exec(query, id)
	if err != nil {
		return errors.New("không thể cập nhật số lượng sử dụng voucher")
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("voucher đã hết lượt sử dụng")
	}

	return nil
}

// UpdateStatus thay đổi trạng thái active của một voucher.
func (r *PostgresVoucherRepository) UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error {
	query := `UPDATE vouchers SET is_active = $1, updated_at = NOW() WHERE id = $2`

	res, err := r.DB.ExecContext(ctx, query, isActive, voucherID)
	if err != nil {
		return fmt.Errorf("không thể cập nhật trạng thái voucher: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return voucher.ErrVoucherNotFound // Dùng lại lỗi cũ vì voucher không tồn tại
	}

	return nil
}

// GetByID lấy thông tin voucher bằng ID.
func (r *PostgresVoucherRepository) GetByID(ctx context.Context, id int64) (*voucher.Voucher, error) {
	query := `SELECT id, code, type, value, min_order_value, quantity, used_quantity, start_time, end_time, is_active, apply_to, description
			   FROM vouchers
			   WHERE id = $1`

	var v voucher.Voucher
	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&v.ID, &v.Code, &v.Type, &v.Value, &v.MinOrderValue, &v.Quantity, &v.UsedQuantity, &v.StartTime, &v.EndTime, &v.IsActive, &v.ApplyTo, &v.Description,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, voucher.ErrVoucherNotFound
		}
		return nil, err
	}
	return &v, nil
}

// Update cập nhật toàn bộ thông tin của một voucher.
func (r *PostgresVoucherRepository) Update(ctx context.Context, v *voucher.Voucher) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `UPDATE vouchers SET
				type = $1, value = $2, min_order_value = $3, max_discount = $4, quantity = $5, start_time = $6,
				end_time = $7, is_active = $8, apply_to = $9, description = $10, updated_at = NOW()
			  WHERE id = $11`
	_, err = tx.ExecContext(ctx, query,
		v.Type, v.Value, v.MinOrderValue, v.MaxDiscount, v.Quantity, v.StartTime,
		v.EndTime, v.IsActive, v.ApplyTo, v.Description, v.ID)
	if err != nil {
		return err
	}

	// Xóa các liên kết cũ
	_, err = tx.ExecContext(ctx, "DELETE FROM voucher_products WHERE voucher_id = $1", v.ID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM voucher_categories WHERE voucher_id = $1", v.ID)
	if err != nil {
		return err
	}

	// Thêm các liên kết mới
	if v.ApplyTo == voucher.ApplyToSpecificProducts && len(v.ProductIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO voucher_products (voucher_id, product_id) VALUES ($1, $2)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, pid := range v.ProductIDs {
			if _, err := stmt.ExecContext(ctx, v.ID, pid); err != nil {
				return err
			}
		}
	} else if v.ApplyTo == voucher.ApplyToSpecificCategories && len(v.CategoryIDs) > 0 {
		// Tương tự cho categories
	}

	return tx.Commit()
}

// Delete xóa một voucher khỏi CSDL.
func (r *PostgresVoucherRepository) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM vouchers WHERE id = $1"
	res, err := r.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return voucher.ErrVoucherNotFound
	}
	return nil
}
