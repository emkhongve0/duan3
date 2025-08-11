-- Bảng chính để định nghĩa một chương trình Flash Sale
CREATE TABLE flash_sales (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Bảng trung gian để lưu thông tin sản phẩm trong một đợt Flash Sale
CREATE TABLE flash_sale_products (
    id BIGSERIAL PRIMARY KEY,
    flash_sale_id BIGINT NOT NULL,
    product_variant_id BIGINT NOT NULL, -- Chúng ta sẽ sale theo từng biến thể sản phẩm (SKU)
    sale_price DECIMAL(10, 2) NOT NULL,
    quantity INT NOT NULL, -- Số lượng sản phẩm bán ra trong đợt sale này
    sold_quantity INT NOT NULL DEFAULT 0, -- Số lượng đã bán
    
    CONSTRAINT fk_flash_sale
        FOREIGN KEY(flash_sale_id) 
        REFERENCES flash_sales(id)
        ON DELETE CASCADE, -- Nếu chương trình sale bị xóa, các sản phẩm sale cũng bị xóa
        
    CONSTRAINT fk_product_variant
        FOREIGN KEY(product_variant_id) 
        REFERENCES product_variants(id)
        ON DELETE CASCADE,

    -- Đảm bảo một biến thể sản phẩm chỉ có thể tham gia một chương trình sale tại một thời điểm
    UNIQUE (flash_sale_id, product_variant_id) 
);

-- Thêm index để tăng tốc độ truy vấn
CREATE INDEX idx_flash_sales_active ON flash_sales (start_time, end_time);
CREATE INDEX idx_flash_sale_products_lookup ON flash_sale_products (flash_sale_id);