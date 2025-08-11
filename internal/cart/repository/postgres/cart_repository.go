package postgres

import (
	"database/sql"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/product"
	"errors"
)

type PostgresCartRepository struct {
	DB *sql.DB
}

// GetItemByID lấy một cart_item bằng ID của chính nó.
func (r *PostgresCartRepository) GetItemByID(cartItemID int64) (*cart.CartItem, error) {
	query := `SELECT id, cart_id, product_variant_id, quantity FROM cart_items WHERE id = $1`
	var item cart.CartItem
	err := r.DB.QueryRow(query, cartItemID).Scan(&item.ID, &item.CartID, &item.ProductVariantID, &item.Quantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, cart.ErrCartItemNotFound
		}
		return nil, err
	}
	return &item, nil
}

// UpdateItemQuantityByID cập nhật số lượng của một item dựa trên ID của item đó.
func (r *PostgresCartRepository) UpdateItemQuantityByID(cartItemID int64, quantity int) error {
	query := `UPDATE cart_items SET quantity = $1, updated_at = now() WHERE id = $2`
	_, err := r.DB.Exec(query, quantity, cartItemID)
	return err
}

// RemoveItem xóa một sản phẩm khỏi giỏ hàng VÀ kiểm tra quyền sở hữu.
// Chỉ xóa nếu cart_item thuộc về giỏ hàng của đúng userID.
func (r *PostgresCartRepository) RemoveItem(userID, cartItemID int64) error {
	query := `
        DELETE FROM cart_items
        WHERE id = $1 AND cart_id IN (SELECT id FROM carts WHERE user_id = $2)`

	res, err := r.DB.Exec(query, cartItemID, userID)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return cart.ErrCartItemNotFound // Item không tồn tại hoặc không thuộc về user này
	}
	return nil
}

// BỔ SUNG HÀM KHỞI TẠO CÒN THIẾU
func NewPostgresCartRepository(db *sql.DB) *PostgresCartRepository {
	return &PostgresCartRepository{DB: db}
}

func (r *PostgresCartRepository) GetByUserID(userID int64) (*cart.Cart, error) {
	queryCart := `SELECT id, user_id FROM carts WHERE user_id = $1`
	var c cart.Cart
	err := r.DB.QueryRow(queryCart, userID).Scan(&c.ID, &c.UserID)
	if err != nil {
		return nil, err
	}

	queryItems := `
		SELECT 
			ci.id, ci.cart_id, ci.product_variant_id, ci.quantity,
			pv.id, pv.product_id, pv.sku, pv.color, pv.size, pv.original_price, pv.sale_price,
			p.id, p.name
		FROM cart_items ci
		JOIN product_variants pv ON ci.product_variant_id = pv.id
		JOIN products p ON pv.product_id = p.id
		WHERE ci.cart_id = $1`
	rows, err := r.DB.Query(queryItems, c.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []cart.CartItem
	for rows.Next() {
		var item cart.CartItem
		var p product.Product
		var v product.ProductVariant
		if err := rows.Scan(&item.ID, &item.CartID, &item.ProductVariantID, &item.Quantity,
			&v.ID, &v.ProductID, &v.SKU, &v.Color, &v.Size, &v.OriginalPrice, &v.SalePrice,
			&p.ID, &p.Name); err != nil {
			return nil, err
		}
		item.Variant = v
		item.Product = p
		items = append(items, item)
	}
	c.Items = items
	return &c, nil
}

func (r *PostgresCartRepository) Create(userID int64) (*cart.Cart, error) {
	query := `INSERT INTO carts (user_id) VALUES ($1) RETURNING id, created_at, updated_at`
	var c cart.Cart
	c.UserID = userID
	err := r.DB.QueryRow(query, userID).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PostgresCartRepository) UpdateItemQuantity(cartID, variantID int64, quantity int) error {
	query := `UPDATE cart_items SET quantity = $1, updated_at = now() WHERE cart_id = $2 AND product_variant_id = $3`
	_, err := r.DB.Exec(query, quantity, cartID, variantID)
	return err
}

func (r *PostgresCartRepository) AddItem(item *cart.CartItem) error {
	// Sửa lỗi: Thêm $4 và RETURNING id
	query := `INSERT INTO cart_items (cart_id, product_variant_id, quantity, flash_sale_product_id)
			   VALUES ($1, $2, $3, $4) RETURNING id`
	// Nhất quán: Sử dụng QueryRow để lấy lại ID
	err := r.DB.QueryRow(query, item.CartID, item.ProductVariantID, item.Quantity, item.FlashSaleProductID).Scan(&item.ID)
	if err != nil {
		return errors.New("không thể thêm sản phẩm vào giỏ hàng") // Giữ nguyên cách xử lý lỗi của bạn
	}
	return nil
}

func (r *PostgresCartRepository) GetItemByCartAndVariant(cartID, variantID int64) (*cart.CartItem, error) {
	query := `SELECT id, cart_id, product_variant_id, quantity FROM cart_items WHERE cart_id = $1 AND product_variant_id = $2`
	var item cart.CartItem
	err := r.DB.QueryRow(query, cartID, variantID).Scan(&item.ID, &item.CartID, &item.ProductVariantID, &item.Quantity)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PostgresCartRepository) ClearCart(cartID int64) error {
	query := `DELETE FROM cart_items WHERE cart_id = $1`
	_, err := r.DB.Exec(query, cartID)
	return err
}

func (r *PostgresCartRepository) DeleteByUserID(tx *sql.Tx, userID int64) error {
	var cartID int64
	err := tx.QueryRow("SELECT id FROM carts WHERE user_id = $1", userID).Scan(&cartID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		} // Không có giỏ hàng, coi như thành công
		return errors.New("không thể tìm giỏ hàng để xóa")
	}

	// Xóa các items trước để không vi phạm foreign key
	if _, err := tx.Exec("DELETE FROM cart_items WHERE cart_id = $1", cartID); err != nil {
		return errors.New("không thể xóa các sản phẩm trong giỏ hàng")
	}

	// Xóa giỏ hàng cha
	if _, err := tx.Exec("DELETE FROM carts WHERE id = $1", cartID); err != nil {
		return errors.New("không thể xóa giỏ hàng")
	}
	return nil
}
