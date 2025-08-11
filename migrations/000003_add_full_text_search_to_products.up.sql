-- Thêm một cột tsvector để lưu trữ nội dung đã được chuẩn hóa để tìm kiếm
ALTER TABLE products ADD COLUMN search_vector tsvector;

-- Tạo một function để tự động cập nhật cột search_vector khi có thay đổi
-- Function này sẽ kết hợp tên (name) và mô tả (description)
-- và gán trọng số 'A' (cao nhất) cho tên, 'B' cho mô tả.
-- Điều này giúp các kết quả khớp với tên sản phẩm được ưu tiên hiển thị trước.
CREATE OR REPLACE FUNCTION update_product_search_vector()
RETURNS TRIGGER AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('simple', COALESCE(NEW.name, '')), 'A') ||
        setweight(to_tsvector('simple', COALESCE(NEW.description, '')), 'B');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Tạo một trigger để gọi function trên mỗi lần INSERT hoặc UPDATE trên bảng products
CREATE TRIGGER product_search_vector_update
BEFORE INSERT OR UPDATE ON products
FOR EACH ROW EXECUTE FUNCTION update_product_search_vector();

-- Cập nhật search_vector cho các sản phẩm đã tồn tại
UPDATE products SET search_vector =
    setweight(to_tsvector('simple', COALESCE(name, '')), 'A') ||
    setweight(to_tsvector('simple', COALESCE(description, '')), 'B');

-- Tạo GIN index để tăng tốc độ tìm kiếm full-text
CREATE INDEX product_search_vector_idx ON products USING GIN(search_vector);