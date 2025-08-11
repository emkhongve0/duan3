-- Dùng extension để tạo chuỗi ngẫu nhiên cho mã voucher
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Tạo một kiểu ENUM để định nghĩa các loại giảm giá
CREATE TYPE voucher_type AS ENUM ('fixed_amount', 'percentage');

CREATE TABLE vouchers (
    id BIGSERIAL PRIMARY KEY,
    -- Mã voucher, ví dụ: "SALE50K", "FREESHIP". UNIQUE để đảm bảo không trùng.
    code VARCHAR(50) NOT NULL UNIQUE,
    type voucher_type NOT NULL,
    
    -- Giá trị giảm giá. Nếu là percentage thì lưu dạng số thập phân (vd: 0.1 cho 10%)
    value DECIMAL(10, 2) NOT NULL,
    
    -- Điều kiện áp dụng
    min_order_value DECIMAL(10, 2) DEFAULT 0, -- Giá trị đơn hàng tối thiểu
    
    -- Số lượng và thời gian
    quantity INT NOT NULL, -- Tổng số lượt sử dụng
    used_quantity INT NOT NULL DEFAULT 0, -- Số lượt đã sử dụng
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE, -- Cho phép admin bật/tắt voucher
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Thêm index cho cột 'code' để tăng tốc độ tìm kiếm
CREATE INDEX idx_vouchers_code ON vouchers (code);

-- Thêm một bảng trung gian để lưu lại voucher nào đã được áp dụng cho order nào
CREATE TABLE order_vouchers (
    order_id BIGINT NOT NULL,
    voucher_code VARCHAR(50) NOT NULL,
    discount_amount DECIMAL(10, 2) NOT NULL,
    PRIMARY KEY (order_id, voucher_code),
    CONSTRAINT fk_order
        FOREIGN KEY(order_id) 
        REFERENCES orders(id)
        ON DELETE CASCADE
);

-- (Tùy chọn) Thêm một voucher mẫu để test
INSERT INTO vouchers (code, type, value, min_order_value, quantity, start_time, end_time)
VALUES 
('GIAM50K', 'fixed_amount', 50000, 200000, 100, NOW(), NOW() + INTERVAL '30 days');