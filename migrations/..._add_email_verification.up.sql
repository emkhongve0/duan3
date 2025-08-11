-- Thêm cột để biết email đã được xác thực hay chưa
ALTER TABLE users
ADD COLUMN is_email_verified BOOLEAN NOT NULL DEFAULT FALSE;

-- Tạo bảng để lưu các token dùng một lần (ví dụ: xác thực email, reset mật khẩu)
CREATE TABLE verification_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    -- Token đã được băm để bảo mật
    token_hash VARCHAR(255) NOT NULL UNIQUE,
    -- Context để phân biệt loại token
    context VARCHAR(100) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_verification_tokens_token_hash ON verification_tokens (token_hash);