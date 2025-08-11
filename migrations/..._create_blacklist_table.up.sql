-- Tạo bảng để lưu các mục trong danh sách đen
CREATE TABLE blacklist (
    id BIGSERIAL PRIMARY KEY,
    -- `type` cho biết đây là loại blacklist nào (ví dụ: 'ip', 'email', 'user_id')
    type VARCHAR(50) NOT NULL,
    -- `value` là giá trị cần chặn (ví dụ: '192.168.1.10', 'spam@example.com')
    value VARCHAR(255) NOT NULL,
    -- Lý do bị chặn để admin có thể tham khảo
    reason TEXT,
    -- Thời gian hết hạn, nếu NULL nghĩa là chặn vĩnh viễn
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- Đảm bảo không có cặp (type, value) nào bị trùng lặp
    UNIQUE (type, value)
);

-- Tạo index để tăng tốc độ truy vấn
CREATE INDEX idx_blacklist_type_value ON blacklist (type, value);