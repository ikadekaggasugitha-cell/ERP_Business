ALTER TABLE md.item
    DROP CONSTRAINT IF EXISTS ck_item_nonneg_metrics,
    DROP CONSTRAINT IF EXISTS ck_item_valuation_method,
    DROP COLUMN IF EXISTS sales_account_id,
    DROP COLUMN IF EXISTS default_sales_price,
    DROP COLUMN IF EXISTS cogs_account_id,
    DROP COLUMN IF EXISTS inventory_account_id,
    DROP COLUMN IF EXISTS standard_cost,
    DROP COLUMN IF EXISTS valuation_method,
    DROP COLUMN IF EXISTS safety_stock,
    DROP COLUMN IF EXISTS reorder_point,
    DROP COLUMN IF EXISTS lead_time_days,
    DROP COLUMN IF EXISTS default_vendor_id;

ALTER TABLE md.party
    DROP CONSTRAINT IF EXISTS ck_party_payment_terms_days,
    DROP CONSTRAINT IF EXISTS ck_party_credit_limit,
    DROP COLUMN IF EXISTS is_credit_blocked,
    DROP COLUMN IF EXISTS currency_code,
    DROP COLUMN IF EXISTS payment_terms_days,
    DROP COLUMN IF EXISTS credit_limit;
