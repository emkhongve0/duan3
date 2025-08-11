-- Thêm cột để lưu ID của sản phẩm trong bảng flash_sale_products
-- Cột này có thể là NULL, nghĩa là nếu nó NULL thì đây là hàng thường, ngược lại là hàng flash sale.
ALTER TABLE cart_items
ADD COLUMN flash_sale_product_id BIGINT;

-- Thêm một foreign key (tùy chọn nhưng khuyến khích) để đảm bảo toàn vẹn dữ liệu
-- ON DELETE SET NULL: Nếu sản phẩm bị xóa khỏi chương trình sale, các giỏ hàng chứa nó sẽ trở thành hàng thường (giá có thể cần cập nhật sau)
ALTER TABLE cart_items
ADD CONSTRAINT fk_flash_sale_product
FOREIGN KEY (flash_sale_product_id)
REFERENCES flash_sale_products(id)
ON DELETE SET NULL;