-- Thêm cột để xác định phạm vi áp dụng của voucher
ALTER TABLE vouchers
ADD COLUMN apply_to VARCHAR(50) NOT NULL DEFAULT 'all';

-- Bảng trung gian để liên kết voucher với các sản phẩm cụ thể
CREATE TABLE voucher_products (
    voucher_id BIGINT NOT NULL,
    product_id BIGINT NOT NULL,
    PRIMARY KEY (voucher_id, product_id),
    CONSTRAINT fk_voucher
        FOREIGN KEY(voucher_id)
        REFERENCES vouchers(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_product
        FOREIGN KEY(product_id)
        REFERENCES products(id)
        ON DELETE CASCADE
);

-- Bảng trung gian để liên kết voucher với các danh mục cụ thể
CREATE TABLE voucher_categories (
    voucher_id BIGINT NOT NULL,
    category_id BIGINT NOT NULL,
    PRIMARY KEY (voucher_id, category_id),
    CONSTRAINT fk_voucher
        FOREIGN KEY(voucher_id)
        REFERENCES vouchers(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_category
        FOREIGN KEY(category_id)
        REFERENCES categories(id)
        ON DELETE CASCADE
);

-- Bảng để theo dõi việc người dùng đã sử dụng voucher nào
-- Giúp giới hạn mỗi người chỉ dùng 1 lần
CREATE TABLE user_vouchers (
    user_id BIGINT NOT NULL,
    voucher_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL, -- Lưu lại ID đơn hàng đã sử dụng
    used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, voucher_id), -- Mỗi user chỉ được dùng 1 voucher 1 lần
    CONSTRAINT fk_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_voucher
        FOREIGN KEY(voucher_id)
        REFERENCES vouchers(id)
        ON DELETE CASCADE,
	CONSTRAINT fk_order
        FOREIGN KEY(order_id)
        REFERENCES orders(id)
        ON DELETE CASCADE
);