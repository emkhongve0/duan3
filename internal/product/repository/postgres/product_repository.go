package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/product"
	"errors"
	"fmt"
	"strings"
	"time"
)

type PostgresProductRepository struct {
	DB *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) *PostgresProductRepository {
	return &PostgresProductRepository{DB: db}
}

func (r *PostgresProductRepository) Create(p *product.Product) error {
	tx, err := r.DB.BeginTx(context.Background(), nil)
	if err != nil {
		return errors.New("không thể bắt đầu transaction")
	}
	defer tx.Rollback()

	productQuery := `INSERT INTO products (name, description, material, usage_instructions, created_at, updated_at)
					 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	err = tx.QueryRow(productQuery, p.Name, p.Description, p.Material, p.UsageInstructions, p.CreatedAt, p.UpdatedAt).Scan(&p.ID)
	if err != nil {
		return errors.New("không thể tạo sản phẩm cha")
	}

	variantQuery := `INSERT INTO product_variants (product_id, sku, color, size, original_price, sale_price)
					 VALUES ($1, $2, $3, $4, $5, $6)`
	for _, variant := range p.Variants {
		_, err := tx.Exec(variantQuery, p.ID, variant.SKU, variant.Color, variant.Size, variant.OriginalPrice, variant.SalePrice)
		if err != nil {
			return errors.New("không thể tạo biến thể sản phẩm")
		}
	}

	imageQuery := `INSERT INTO product_images (product_id, image_url, is_primary)
				   VALUES ($1, $2, $3)`
	for _, image := range p.Images {
		_, err := tx.Exec(imageQuery, p.ID, image.ImageURL, image.IsPrimary)
		if err != nil {
			return errors.New("không thể thêm hình ảnh sản phẩm")
		}
	}

	return tx.Commit()
}

func (r *PostgresProductRepository) GetByID(id int64) (*product.Product, error) {
	queryProduct := `SELECT id, name, description, material, usage_instructions, created_at, updated_at
					 FROM products WHERE id = $1`
	var p product.Product
	err := r.DB.QueryRow(queryProduct, id).Scan(&p.ID, &p.Name, &p.Description, &p.Material, &p.UsageInstructions, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	queryVariants := `SELECT id, product_id, sku, color, size, original_price, sale_price
					  FROM product_variants WHERE product_id = $1`
	rows, err := r.DB.Query(queryVariants, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var variants []product.ProductVariant
	for rows.Next() {
		var v product.ProductVariant
		if err := rows.Scan(&v.ID, &v.ProductID, &v.SKU, &v.Color, &v.Size, &v.OriginalPrice, &v.SalePrice); err != nil {
			return nil, err
		}
		variants = append(variants, v)
	}
	p.Variants = variants

	queryImages := `SELECT id, product_id, image_url, is_primary FROM product_images WHERE product_id = $1`
	imgRows, err := r.DB.Query(queryImages, id)
	if err != nil {
		return nil, err
	}
	defer imgRows.Close()
	var images []product.ProductImage
	for imgRows.Next() {
		var i product.ProductImage
		if err := imgRows.Scan(&i.ID, &i.ProductID, &i.ImageURL, &i.IsPrimary); err != nil {
			return nil, err
		}
		images = append(images, i)
	}
	p.Images = images

	return &p, nil
}

func (r *PostgresProductRepository) GetAll(limit, offset int) ([]product.Product, error) {
	// Logic lấy danh sách sản phẩm (có thể phức tạp hơn với JOIN)
	return nil, nil // Tạm thời
}

func (r *PostgresProductRepository) Update(p *product.Product) error {
	// Logic cập nhật sản phẩm (cần transaction)
	return nil // Tạm thời
}

func (r *PostgresProductRepository) Delete(id int64) error {
	// Logic xóa sản phẩm (cần transaction để xóa cả variants và images)
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM product_images WHERE product_id = $1", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM product_variants WHERE product_id = $1", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM products WHERE id = $1", id); err != nil {
		return err
	}

	return tx.Commit()
}

// GetSuggestedProducts lấy các sản phẩm cùng danh mục (trừ chính sản phẩm đó).
func (r *PostgresProductRepository) GetSuggestedProducts(productID int64, limit int) ([]product.Product, error) {
	query := `
        SELECT p.id, p.name -- Lấy các thông tin cơ bản để hiển thị thumbnail
        FROM products p
        JOIN product_categories pc ON p.id = pc.product_id
        WHERE pc.category_id IN (
            -- Tìm tất cả danh mục của sản phẩm hiện tại
            SELECT category_id FROM product_categories WHERE product_id = $1
        )
        AND p.id != $1 -- Loại trừ chính sản phẩm đang xem
        GROUP BY p.id
        ORDER BY RANDOM() -- Lấy ngẫu nhiên
        LIMIT $2;`

	rows, err := r.DB.Query(query, productID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []product.Product
	for rows.Next() {
		var p product.Product
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
		// (Lưu ý: hàm này chỉ lấy thông tin cơ bản, cần query thêm ảnh nếu muốn hiển thị)
		products = append(products, p)
	}
	return products, nil
}

func (r *PostgresProductRepository) RecordProductView(ctx context.Context, userID, productID int64) error {
	query := `
        INSERT INTO user_viewed_products (user_id, product_id, viewed_at)
        VALUES ($1, $2, NOW())
        ON CONFLICT (user_id, product_id) 
        DO UPDATE SET viewed_at = NOW();`

	_, err := r.DB.ExecContext(ctx, query, userID, productID)
	return err
}

// Search tìm kiếm sản phẩm dựa trên query full-text search.
// Hàm này là một phương thức của *PostgresProductRepository.
func (r *PostgresProductRepository) Search(ctx context.Context, query string, filters product.SearchFilters) ([]product.Product, error) {
	var products []product.Product

	// Sử dụng strings.Builder để xây dựng query một cách an toàn và hiệu quả
	var queryBuilder strings.Builder
	// args sẽ chứa các giá trị cho placeholder ($1, $2, ...) để tránh SQL Injection
	var args []interface{}

	// Câu lệnh SELECT cơ bản, JOIN với bảng variants để có thể lọc theo giá
	// và JOIN với product_categories để lọc theo danh mục.
	queryBuilder.WriteString(`
		SELECT DISTINCT p.id, p.name, p.description, p.material, p.usage_instructions, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN product_variants pv ON p.id = pv.product_id
	`)

	// Chỉ JOIN với bảng trung gian khi cần lọc theo danh mục
	if filters.CategoryID != nil {
		queryBuilder.WriteString(" INNER JOIN product_categories pc ON p.id = pc.product_id")
	}

	queryBuilder.WriteString(" WHERE 1=1")

	// 1. Thêm điều kiện tìm kiếm full-text (nếu có)
	if query != "" {
		queryBuilder.WriteString(" AND p.search_vector @@ plainto_tsquery('simple', $1)")
		args = append(args, query)
	}

	argIndex := len(args) + 1

	// 2. Thêm các bộ lọc (filters)
	if filters.MinPrice != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND pv.sale_price >= $%d", argIndex))
		args = append(args, *filters.MinPrice)
		argIndex++
	}
	if filters.MaxPrice != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND pv.sale_price <= $%d", argIndex))
		args = append(args, *filters.MaxPrice)
		argIndex++
	}
	if filters.CategoryID != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND pc.category_id = $%d", argIndex))
		args = append(args, *filters.CategoryID)
		argIndex++
	}

	// 3. Thêm sắp xếp (ORDER BY)
	// GROUP BY là cần thiết vì chúng ta sử dụng hàm tổng hợp (MIN/MAX) trong ORDER BY
	queryBuilder.WriteString(" GROUP BY p.id")

	orderByClause := ""
	// Ưu tiên sắp xếp theo độ liên quan (rank) nếu có từ khóa tìm kiếm
	if query != "" {
		orderByClause = "ts_rank(p.search_vector, plainto_tsquery('simple', $1)) DESC"
	}

	// Thêm các tùy chọn sắp xếp khác
	switch filters.SortBy {
	case "price_asc":
		// Nếu đã có order by rank, thêm dấu phẩy
		if orderByClause != "" {
			orderByClause += ", "
		}
		orderByClause += "MIN(pv.sale_price) ASC"
	case "price_desc":
		if orderByClause != "" {
			orderByClause += ", "
		}
		orderByClause += "MAX(pv.sale_price) DESC"
	case "newest":
		if orderByClause != "" {
			orderByClause += ", "
		}
		orderByClause += "p.created_at DESC"
	}

	// Chỉ thêm ORDER BY nếu có điều kiện sắp xếp
	if orderByClause != "" {
		queryBuilder.WriteString(" ORDER BY " + orderByClause)
	}

	// 4. Thêm phân trang (LIMIT, OFFSET)
	offset := (filters.Page - 1) * filters.Limit
	queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d", argIndex))
	args = append(args, filters.Limit)
	argIndex++

	queryBuilder.WriteString(fmt.Sprintf(" OFFSET $%d", argIndex))
	args = append(args, offset)

	// Thực thi câu lệnh
	finalQuery := queryBuilder.String()
	rows, err := r.DB.QueryContext(ctx, finalQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("lỗi khi truy vấn tìm kiếm sản phẩm: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p product.Product
		// Câu lệnh Scan giữ nguyên như hàm cũ của bạn
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Material, &p.UsageInstructions, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("lỗi khi đọc kết quả tìm kiếm: %w", err)
		}
		products = append(products, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("lỗi sau khi duyệt kết quả tìm kiếm: %w", err)
	}

	return products, nil
}

// GetSuggestions lấy ra các gợi ý tên sản phẩm dựa trên tiền tố.
// Hàm này cũng là một phương thức của *PostgresProductRepository.
func (r *PostgresProductRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	var suggestions []string

	// ILIKE không phân biệt hoa thường, '%' là ký tự đại diện.
	suggestionQuery := `
		SELECT DISTINCT name
		FROM products
		WHERE name ILIKE $1 || '%'
		ORDER BY name ASC
		LIMIT $2`

	rows, err := r.DB.QueryContext(ctx, suggestionQuery, query, limit)
	if err != nil {
		return nil, fmt.Errorf("lỗi khi truy vấn gợi ý tìm kiếm: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("lỗi khi đọc kết quả gợi ý: %w", err)
		}
		suggestions = append(suggestions, name)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("lỗi sau khi duyệt kết quả gợi ý: %w", err)
	}

	return suggestions, nil
}

func (r *PostgresProductRepository) GetVariantByID(ctx context.Context, variantID int64) (*product.ProductVariant, error) {
	// Chỉ chọn những cột đã có trong struct ProductVariant của bạn.
	query := `SELECT id, product_id, sku, color, size, original_price, sale_price, created_at, updated_at
			   FROM product_variants
			   WHERE id = $1`

	var variant product.ProductVariant
	// Chỉ đọc những trường đã có trong struct ProductVariant của bạn.
	err := r.DB.QueryRowContext(ctx, query, variantID).Scan(
		&variant.ID,
		&variant.ProductID,
		&variant.SKU,
		&variant.Color,
		&variant.Size,
		&variant.OriginalPrice,
		&variant.SalePrice,
		&variant.CreatedAt,
		&variant.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// Để nhất quán, chúng ta trả về nil, nil giống như hàm GetByID của bạn
			// để tầng usecase có thể xử lý lỗi "not found".
			return nil, nil
		}
		return nil, fmt.Errorf("không thể lấy biến thể sản phẩm bằng ID: %w", err)
	}

	return &variant, nil
}

func (r *PostgresProductRepository) DecrementStock(tx *sql.Tx, variantID int64, quantity int) error {
	query := `UPDATE product_variants SET stock_quantity = stock_quantity - $1 WHERE id = $2 AND stock_quantity >= $1`

	res, err := tx.Exec(query, quantity, variantID)
	if err != nil {
		return errors.New("không thể cập nhật kho sản phẩm")
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("sản phẩm đã hết hàng hoặc không đủ số lượng")
	}
	return nil
}
