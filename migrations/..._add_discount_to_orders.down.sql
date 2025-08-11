ALTER TABLE orders
DROP COLUMN IF EXISTS sub_total,
DROP COLUMN IF EXISTS discount_amount,
DROP COLUMN IF EXISTS applied_voucher_code;