CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Thêm một số danh mục mẫu
INSERT INTO categories (name) VALUES ('Áo Thun'), ('Áo Sơ Mi'), ('Quần Jeans'), ('Phụ Kiện');