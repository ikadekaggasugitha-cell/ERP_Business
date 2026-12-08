DROP TABLE IF EXISTS so.pricing_condition;

ALTER TABLE so.so_line
    DROP COLUMN IF EXISTS net_amount,
    DROP COLUMN IF EXISTS tax_amount,
    DROP COLUMN IF EXISTS discount_amount;

ALTER TABLE so.sales_order
    DROP CONSTRAINT IF EXISTS ck_so_credit_check_status,
    DROP COLUMN IF EXISTS credit_check_status;

ALTER TABLE so.masterdata_cache
    DROP COLUMN IF EXISTS is_credit_blocked,
    DROP COLUMN IF EXISTS credit_limit;
