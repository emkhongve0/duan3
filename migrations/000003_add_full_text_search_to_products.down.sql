DROP INDEX IF EXISTS product_search_vector_idx;
DROP TRIGGER IF EXISTS product_search_vector_update ON products;
DROP FUNCTION IF EXISTS update_product_search_vector();
ALTER TABLE products DROP COLUMN IF EXISTS search_vector;