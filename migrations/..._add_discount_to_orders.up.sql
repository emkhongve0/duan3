-- Thêm các cột để lưu tổng tiền gốc, số tiền được giảm, và tổng tiền cuối cùng
ALTER TABLE orders
ADD COLUMN sub_total DECIMAL(15, 2) NOT NULL DEFAULT 0, -- Tổng tiền hàng trước khi giảm giá
ADD COLUMN discount_amount DECIMAL(15, 2) NOT NULL DEFAULT 0, -- Số tiền được giảm
ADD COLUMN applied_voucher_code VARCHAR(50); -- Mã voucher đã áp dụng

-- Cập nhật các đơn hàng cũ: gán sub_total = total_amount
UPDATE orders SET sub_total = total_amount;