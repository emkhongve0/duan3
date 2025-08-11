-- Thêm cột để lưu lý do hủy và thời điểm hủy
ALTER TABLE orders
ADD COLUMN cancel_reason TEXT,
ADD COLUMN cancelled_at TIMESTAMPTZ;