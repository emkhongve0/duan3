-- Tạo bảng để lưu trữ mã OTP
CREATE TABLE otps (
    id BIGSERIAL PRIMARY KEY,
    -- Dùng để phân loại OTP, ví dụ: 'order_tracking', 'password_reset'
    context VARCHAR(100) NOT NULL,
    -- Định danh cho OTP, ví dụ: mã đơn hàng hoặc email người dùng
    identifier VARCHAR(255) NOT NULL,
    -- Mã OTP đã được băm để tăng cường bảo mật
    otp_hash VARCHAR(255) NOT NULL,
    -- Thời điểm OTP hết hạn
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tạo index để tăng tốc độ tìm kiếm OTP
CREATE INDEX idx_otps_context_identifier ON otps (context, identifier);