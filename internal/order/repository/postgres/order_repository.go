package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/order"
	"e-commerce-backend/internal/voucher"
	"errors"
	"fmt"
	"strings"
)

type PostgresOrderRepository struct {
	DB *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{DB: db}
}

// Create là hàm duy nhất quản lý toàn bộ transaction cho việc đặt hàng.
func (r *PostgresOrderRepository) Create(o *order.Order, v *voucher.Voucher) error {
	tx, err := r.DB.BeginTx(context.Background(), nil)
	if err != nil {
		return errors.New("không thể bắt đầu transaction")
	}
	defer tx.Rollback()

	// 1. Tạo bản ghi order (CẬP NHẬT: thêm các cột sub_total, discount_amount, applied_voucher_code)
	orderQuery := `INSERT INTO orders (user_id, sub_total, discount_amount, total_amount, applied_voucher_code, status, shipping_address, order_code)
				   VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`
	err = tx.QueryRow(orderQuery, o.UserID, o.SubTotal, o.DiscountAmount, o.TotalAmount, o.AppliedVoucherCode, o.Status, o.ShippingAddress, o.OrderCode).Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return errors.New("không thể tạo bản ghi order")
	}

	// 2. Ghi lại lịch sử trạng thái ban đầu (giữ nguyên)
	historyQuery := `INSERT INTO order_status_history (order_id, status) VALUES ($1, $2)`
	_, err = tx.Exec(historyQuery, o.ID, o.Status)
	if err != nil {
		return errors.New("không thể ghi lại lịch sử trạng thái đơn hàng")
	}

	// 3. Xử lý order items, giảm tồn kho thường và tồn kho flash sale (giữ nguyên)
	itemQuery := `INSERT INTO order_items (order_id, product_variant_id, quantity, price)
				  VALUES ($1, $2, $3, $4)`
	for _, item := range o.Items {
		if item.FlashSaleProductID != nil {
			if err := r.incrementSoldCount(tx, *item.FlashSaleProductID, item.Quantity); err != nil {
				return fmt.Errorf("sản phẩm flash sale (ID: %d) đã hết hàng: %w", item.ProductVariantID, err)
			}
		} else {
			if err := r.decrementStock(tx, item.ProductVariantID, item.Quantity); err != nil {
				return fmt.Errorf("sản phẩm (ID: %d) đã hết hàng: %w", item.ProductVariantID, err)
			}
		}

		if _, err := tx.Exec(itemQuery, o.ID, item.ProductVariantID, item.Quantity, item.Price); err != nil {
			return errors.New("không thể tạo bản ghi order item")
		}
	}

	// 4. Xử lý VOUCHER nếu có voucher được áp dụng
	if v != nil {
		// 4a. Tăng số lượt đã sử dụng của voucher
		if err := r.incrementVoucherUsage(tx, v.ID); err != nil {
			return err
		}
		// 4b. Ghi nhận user này đã dùng voucher này cho đơn hàng này
		if err := r.recordUserVoucherUsage(tx, o.UserID, v.ID, o.ID); err != nil {
			return err
		}
		// === PHẦN SỬA LỖI: THÊM LẠI LỜI GỌI HÀM BỊ THIẾU ===
		// 4c. Lưu lại thông tin giảm giá vào bảng order_vouchers
		if err := r.recordOrderVoucher(tx, o.ID, v.Code, o.DiscountAmount); err != nil {
			return err
		}
	}

	// 5. Xóa giỏ hàng (giữ nguyên)
	if err := r.clearCart(tx, o.UserID); err != nil {
		return err
	}

	// 6. Nếu mọi thứ thành công, commit transaction
	return tx.Commit()
}

func (r *PostgresOrderRepository) decrementStock(tx *sql.Tx, variantID int64, quantity int) error {
	query := `UPDATE product_variants SET stock_quantity = stock_quantity - $1 WHERE id = $2 AND stock_quantity >= $1`
	res, err := tx.Exec(query, quantity, variantID)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return errors.New("không đủ số lượng tồn kho")
	}
	return nil
}

func (r *PostgresOrderRepository) incrementSoldCount(tx *sql.Tx, fsProductID int64, quantity int) error {
	query := `UPDATE flash_sale_products SET sold_quantity = sold_quantity + $1 WHERE id = $2 AND quantity >= sold_quantity + $1`
	res, err := tx.Exec(query, quantity, fsProductID)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return errors.New("không đủ số lượng flash sale")
	}
	return nil
}

func (r *PostgresOrderRepository) clearCart(tx *sql.Tx, userID int64) error {
	var cartID int64
	err := tx.QueryRow("SELECT id FROM carts WHERE user_id = $1", userID).Scan(&cartID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return errors.New("không thể tìm giỏ hàng để xóa")
	}
	if _, err := tx.Exec("DELETE FROM cart_items WHERE cart_id = $1", cartID); err != nil {
		return errors.New("không thể xóa các sản phẩm trong giỏ")
	}
	if _, err := tx.Exec("DELETE FROM carts WHERE id = $1", cartID); err != nil {
		return errors.New("không thể xóa giỏ hàng")
	}
	return nil
}

func (r *PostgresOrderRepository) GetByUserID(ctx context.Context, userID int64, filter order.ListUserOrdersFilter) ([]order.Order, error) {
	var args []interface{}
	args = append(args, userID)
	argID := 2

	var queryBuilder strings.Builder
	queryBuilder.WriteString(`
		SELECT id, user_id, order_code, total_amount, status, shipping_address, created_at, cancel_reason, cancelled_at
		FROM orders
		WHERE user_id = $1
	`)

	// Thêm điều kiện lọc động
	if filter.Status != nil && *filter.Status != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND status = $%d", argID))
		args = append(args, *filter.Status)
		argID++
	}
	if filter.From != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND created_at >= $%d", argID))
		args = append(args, *filter.From)
		argID++
	}
	if filter.To != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND created_at <= $%d", argID))
		args = append(args, *filter.To)
		argID++
	}

	queryBuilder.WriteString(" ORDER BY created_at DESC")

	// Thực thi query chính
	rows, err := r.DB.QueryContext(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orderMap := make(map[int64]*order.Order)
	var orderIDs []int64

	for rows.Next() {
		var o order.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.OrderCode, &o.TotalAmount, &o.Status, &o.ShippingAddress, &o.CreatedAt, &o.CancelReason, &o.CancelledAt); err != nil {
			return nil, err
		}
		orderMap[o.ID] = &o
		orderIDs = append(orderIDs, o.ID)
	}

	if len(orderIDs) == 0 {
		return []order.Order{}, nil
	}

	// Lấy tất cả item của tất cả order trong một query duy nhất để tối ưu
	queryItems := `
		SELECT oi.id, oi.order_id, oi.product_variant_id, oi.quantity, oi.price
		FROM order_items oi
		WHERE oi.order_id = ANY($1::bigint[])`

	itemRows, err := r.DB.Query(queryItems, orderIDs)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var item order.OrderItem
		if err := itemRows.Scan(&item.ID, &item.OrderID, &item.ProductVariantID, &item.Quantity, &item.Price); err != nil {
			return nil, err
		}
		// Gán item vào đúng order của nó trong map
		if o, ok := orderMap[item.OrderID]; ok {
			o.Items = append(o.Items, item)
		}
	}

	// Chuyển từ map về slice để trả về
	var result []order.Order
	for _, orderID := range orderIDs {
		result = append(result, *orderMap[orderID])
	}

	return result, nil
}

// GetByCodeAndEmail tìm một đơn hàng dựa trên mã và email của người đặt.
func (r *PostgresOrderRepository) GetByCodeAndEmail(ctx context.Context, orderCode, email string) (*order.Order, error) {
	query := `
		SELECT o.id, o.user_id, o.order_code, o.total_amount, o.status, o.shipping_address, o.created_at
		FROM orders o
		JOIN users u ON o.user_id = u.id
		WHERE o.order_code = $1 AND u.email = $2`

	var o order.Order
	err := r.DB.QueryRowContext(ctx, query, orderCode, email).Scan(
		&o.ID, &o.UserID, &o.OrderCode, &o.TotalAmount, &o.Status, &o.ShippingAddress, &o.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, order.ErrOrderNotFound // Sử dụng lỗi domain
		}
		return nil, err
	}

	// (Có thể lấy thêm order_items nếu cần hiển thị chi tiết sản phẩm khi tra cứu)

	return &o, nil
}

// GetStatusHistory lấy toàn bộ lịch sử trạng thái của một đơn hàng.
func (r *PostgresOrderRepository) GetStatusHistory(ctx context.Context, orderID int64) ([]order.OrderStatusHistory, error) {
	query := `SELECT id, order_id, status, notes, created_at
			  FROM order_status_history
			  WHERE order_id = $1
			  ORDER BY created_at ASC`

	rows, err := r.DB.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []order.OrderStatusHistory
	for rows.Next() {
		var h order.OrderStatusHistory
		if err := rows.Scan(&h.ID, &h.OrderID, &h.Status, &h.Notes, &h.CreatedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}

	return history, nil
}

// GetByID lấy một đơn hàng duy nhất bằng ID của nó.
func (r *PostgresOrderRepository) GetByID(ctx context.Context, id int64) (*order.Order, error) {
	// Lấy thông tin chính của đơn hàng
	query := `SELECT id, user_id, order_code, total_amount, status FROM orders WHERE id = $1`
	var o order.Order
	err := r.DB.QueryRowContext(ctx, query, id).Scan(&o.ID, &o.UserID, &o.OrderCode, &o.TotalAmount, &o.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, order.ErrOrderNotFound
		}
		return nil, err
	}

	// --- LOGIC MỚI: Lấy danh sách các sản phẩm thuộc đơn hàng đó ---
	queryItems := `SELECT id, order_id, product_variant_id, quantity, price FROM order_items WHERE order_id = $1`
	rows, err := r.DB.QueryContext(ctx, queryItems, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []order.OrderItem
	for rows.Next() {
		var item order.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductVariantID, &item.Quantity, &item.Price); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	o.Items = items

	return &o, nil
}

// --- HÀM MỚI ---
// UpdateStatus cập nhật trạng thái của một đơn hàng và ghi lại lịch sử.
func (r *PostgresOrderRepository) UpdateStatus(ctx context.Context, orderID int64, status string, reason *string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Cập nhật bảng orders
	updateQuery := "UPDATE orders SET status = $1, updated_at = NOW()"
	args := []interface{}{status, orderID}
	argCount := 2

	if status == order.StatusCancelled {
		updateQuery += ", cancel_reason = $3, cancelled_at = NOW()"
		args = append(args, reason, orderID) // Thêm reason vào args
		argCount = 3
	}
	updateQuery += fmt.Sprintf(" WHERE id = $%d", argCount)

	res, err := tx.ExecContext(ctx, updateQuery, args...)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return order.ErrOrderNotFound
	}

	// Ghi vào bảng order_status_history
	historyQuery := `INSERT INTO order_status_history (order_id, status, notes) VALUES ($1, $2, $3)`
	_, err = tx.ExecContext(ctx, historyQuery, orderID, status, reason)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// --- HÀM HELPER MỚI CHO VOUCHER (private) ---

func (r *PostgresOrderRepository) incrementVoucherUsage(tx *sql.Tx, voucherID int64) error {
	query := `UPDATE vouchers SET used_quantity = used_quantity + 1 WHERE id = $1 AND quantity > used_quantity`
	res, err := tx.Exec(query, voucherID)
	if err != nil {
		return errors.New("không thể cập nhật lượt sử dụng voucher")
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return voucher.ErrVoucherOutOfStock // Dùng lại lỗi domain của voucher
	}
	return nil
}

func (r *PostgresOrderRepository) recordUserVoucherUsage(tx *sql.Tx, userID, voucherID, orderID int64) error {
	query := `INSERT INTO user_vouchers (user_id, voucher_id, order_id) VALUES ($1, $2, $3)`
	_, err := tx.Exec(query, userID, voucherID, orderID)
	if err != nil {
		return errors.New("không thể ghi nhận việc người dùng sử dụng voucher")
	}
	return nil
}

func (r *PostgresOrderRepository) recordOrderVoucher(tx *sql.Tx, orderID int64, code string, discount float64) error {
	query := `INSERT INTO order_vouchers (order_id, voucher_code, discount_amount) VALUES ($1, $2, $3)`
	_, err := tx.Exec(query, orderID, code, discount)
	if err != nil {
		return errors.New("không thể lưu thông tin voucher vào đơn hàng")
	}
	return nil
}

// CreateReturnRequest lưu một yêu cầu trả hàng mới vào CSDL trong một transaction.
func (r *PostgresOrderRepository) CreateReturnRequest(ctx context.Context, req *order.ReturnRequest) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Chèn vào bảng return_requests
	reqQuery := `INSERT INTO return_requests (order_id, user_id, reason, status)
				 VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`
	err = tx.QueryRowContext(ctx, reqQuery, req.OrderID, req.UserID, req.Reason, req.Status).Scan(&req.ID, &req.CreatedAt, &req.UpdatedAt)
	if err != nil {
		return errors.New("không thể tạo yêu cầu trả hàng")
	}

	// 2. Chèn các sản phẩm cần trả
	itemQuery := `INSERT INTO return_request_items (return_request_id, order_item_id, quantity) VALUES ($1, $2, $3)`
	for _, item := range req.Items {
		_, err := tx.ExecContext(ctx, itemQuery, req.ID, item.OrderItemID, item.Quantity)
		if err != nil {
			return errors.New("không thể thêm sản phẩm vào yêu cầu trả hàng")
		}
	}

	// 3. Chèn các hình ảnh (nếu có)
	if len(req.Images) > 0 {
		imageQuery := `INSERT INTO return_request_images (return_request_id, image_url) VALUES ($1, $2)`
		for _, img := range req.Images {
			_, err := tx.ExecContext(ctx, imageQuery, req.ID, img.ImageURL)
			if err != nil {
				return errors.New("không thể thêm hình ảnh vào yêu cầu trả hàng")
			}
		}
	}

	return tx.Commit()
}
