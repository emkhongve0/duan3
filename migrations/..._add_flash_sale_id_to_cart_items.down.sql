ALTER TABLE cart_items DROP CONSTRAINT IF EXISTS fk_flash_sale_product;
ALTER TABLE cart_items DROP COLUMN IF EXISTS flash_sale_product_id;