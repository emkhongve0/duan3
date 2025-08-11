package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/flashsale"
	"errors"
	"time"
)

type PostgresFlashSaleRepository struct {
	DB *sql.DB
}

func NewPostgresFlashSaleRepository(db *sql.DB) *PostgresFlashSaleRepository {
	return &PostgresFlashSaleRepository{DB: db}
}

func (r *PostgresFlashSaleRepository) Create(ctx context.Context, fs *flashsale.FlashSale) error {
	query := `INSERT INTO flash_sales (name, start_time, end_time, created_at, updated_at)
			   VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`
	now := time.Now()
	fs.CreatedAt = now
	fs.UpdatedAt = now

	// Nhất quán: Sử dụng QueryRowContext trực tiếp
	err := r.DB.QueryRowContext(ctx, query, fs.Name, fs.StartTime, fs.EndTime, now, now).Scan(&fs.ID, &fs.CreatedAt, &fs.UpdatedAt)
	if err != nil {
		return errors.New("không thể tạo chương trình flash sale")
	}
	return nil
}

func (r *PostgresFlashSaleRepository) AddProduct(ctx context.Context, fsp *flashsale.FlashSaleProduct) error {
	query := `INSERT INTO flash_sale_products (flash_sale_id, product_variant_id, sale_price, quantity)
			   VALUES ($1, $2, $3, $4) RETURNING id`
	err := r.DB.QueryRowContext(ctx, query, fsp.FlashSaleID, fsp.ProductVariantID, fsp.SalePrice, fsp.Quantity).Scan(&fsp.ID)
	if err != nil {
		return errors.New("không thể thêm sản phẩm vào flash sale")
	}
	return nil
}

func (r *PostgresFlashSaleRepository) GetByID(ctx context.Context, id int64) (*flashsale.FlashSale, error) {
	query := `SELECT id, name, start_time, end_time FROM flash_sales WHERE id = $1`
	var fs flashsale.FlashSale
	err := r.DB.QueryRowContext(ctx, query, id).Scan(&fs.ID, &fs.Name, &fs.StartTime, &fs.EndTime)
	if err != nil {
		// Nhất quán: trả về (nil, nil) khi không tìm thấy
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &fs, nil
}

func (r *PostgresFlashSaleRepository) GetProductByVariant(ctx context.Context, fsID, variantID int64) (*flashsale.FlashSaleProduct, error) {
	query := `SELECT id FROM flash_sale_products WHERE flash_sale_id = $1 AND product_variant_id = $2`
	var fsp flashsale.FlashSaleProduct
	err := r.DB.QueryRowContext(ctx, query, fsID, variantID).Scan(&fsp.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &fsp, nil
}

func (r *PostgresFlashSaleRepository) GetActive(ctx context.Context, now time.Time) ([]flashsale.FlashSale, error) {
	query := `SELECT id, name, start_time, end_time FROM flash_sales
			   WHERE start_time <= $1 AND end_time >= $1 ORDER BY end_time ASC`
	rows, err := r.DB.QueryContext(ctx, query, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sales []flashsale.FlashSale
	for rows.Next() {
		var fs flashsale.FlashSale
		if err := rows.Scan(&fs.ID, &fs.Name, &fs.StartTime, &fs.EndTime); err != nil {
			return nil, err
		}
		sales = append(sales, fs)
	}
	return sales, nil
}

func (r *PostgresFlashSaleRepository) GetProductsBySaleID(ctx context.Context, id int64) ([]flashsale.FlashSaleProduct, error) {
	query := `SELECT id, product_variant_id, sale_price, quantity, sold_quantity
			   FROM flash_sale_products WHERE flash_sale_id = $1`
	rows, err := r.DB.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []flashsale.FlashSaleProduct
	for rows.Next() {
		var fsp flashsale.FlashSaleProduct
		if err := rows.Scan(&fsp.ID, &fsp.ProductVariantID, &fsp.SalePrice, &fsp.Quantity, &fsp.SoldQuantity); err != nil {
			return nil, err
		}
		products = append(products, fsp)
	}
	return products, nil
}

func (r *PostgresFlashSaleRepository) GetActiveSaleForVariant(ctx context.Context, variantID int64, now time.Time) (*flashsale.FlashSaleProduct, error) {
	query := `
		SELECT fsp.id, fsp.flash_sale_id, fsp.product_variant_id, fsp.sale_price, fsp.quantity, fsp.sold_quantity
		FROM flash_sale_products fsp
		JOIN flash_sales fs ON fsp.flash_sale_id = fs.id
		WHERE fsp.product_variant_id = $1
		  AND fs.start_time <= $2 AND fs.end_time >= $2
		LIMIT 1`

	var fsp flashsale.FlashSaleProduct
	err := r.DB.QueryRowContext(ctx, query, variantID, now).Scan(&fsp.ID, &fsp.FlashSaleID, &fsp.ProductVariantID, &fsp.SalePrice, &fsp.Quantity, &fsp.SoldQuantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Không có sale, không phải lỗi
		}
		return nil, err
	}
	return &fsp, nil
}

// IncrementSoldCount tăng số lượng đã bán của một sản phẩm flash sale.
// Hàm này bắt buộc phải được gọi bên trong một transaction (tx) để đảm bảo an toàn.
func (r *PostgresFlashSaleRepository) IncrementSoldCount(tx *sql.Tx, id int64, quantity int) error {
	// Câu lệnh SQL "nguyên tử":
	// - Cập nhật sold_quantity = sold_quantity + ?
	// - CHỈ khi số lượng tồn kho (quantity) >= số lượng đã bán (sold_quantity) + số lượng đang mua (?)
	query := `
		UPDATE flash_sale_products
		SET sold_quantity = sold_quantity + $1
		WHERE id = $2 AND quantity >= sold_quantity + $1`

	res, err := tx.Exec(query, quantity, id)
	if err != nil {
		return errors.New("không thể cập nhật số lượng flash sale")
	}

	// Kiểm tra xem có dòng nào được cập nhật không.
	// Nếu không, nghĩa là điều kiện WHERE đã thất bại (hết hàng).
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return errors.New("không thể lấy số dòng bị ảnh hưởng")
	}
	if rowsAffected == 0 {
		return errors.New("sản phẩm flash sale đã hết hàng hoặc không đủ số lượng")
	}

	return nil
}

// GetFlashSaleProductByID lấy thông tin một sản phẩm sale cụ thể bằng ID của nó.
func (r *PostgresFlashSaleRepository) GetFlashSaleProductByID(ctx context.Context, id int64) (*flashsale.FlashSaleProduct, error) {
	query := `SELECT id, flash_sale_id, product_variant_id, sale_price, quantity, sold_quantity
			   FROM flash_sale_products WHERE id = $1`

	var fsp flashsale.FlashSaleProduct
	err := r.DB.QueryRowContext(ctx, query, id).Scan(&fsp.ID, &fsp.FlashSaleID, &fsp.ProductVariantID, &fsp.SalePrice, &fsp.Quantity, &fsp.SoldQuantity)
	if err != nil {
		if err == sql.ErrNoRows {
			// Nhất quán: trả về (nil, nil) khi không tìm thấy
			return nil, nil
		}
		return nil, err
	}
	return &fsp, nil
}
