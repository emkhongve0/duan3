-- Thêm cột mã đơn hàng (order_code) để người dùng có thể tra cứu dễ dàng
ALTER TABLE orders
ADD COLUMN order_code VARCHAR(20) NOT NULL UNIQUE;

-- Tạo index để tăng tốc độ tra cứu bằng order_code
CREATE INDEX idx_orders_order_code ON orders (order_code);

-- Tạo bảng để lưu lại lịch sử thay đổi trạng thái của đơn hàng
CREATE TABLE order_status_history (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL,
    notes TEXT, -- Ghi chú thêm (ví dụ: lý do hủy)
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_order
        FOREIGN KEY(order_id)
        REFERENCES orders(id)
        ON DELETE CASCADE
);

-- Tạo index cho order_id để truy vấn lịch sử của một đơn hàng nhanh hơn
CREATE INDEX idx_order_status_history_order_id ON order_status_history (order_id);