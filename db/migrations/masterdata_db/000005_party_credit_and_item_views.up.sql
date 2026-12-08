ALTER TABLE md.party
    ADD COLUMN IF NOT EXISTS credit_limit numeric(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS payment_terms_days integer NOT NULL DEFAULT 30,
    ADD COLUMN IF NOT EXISTS currency_code varchar(3) NOT NULL DEFAULT 'IDR',
    ADD COLUMN IF NOT EXISTS is_credit_blocked boolean NOT NULL DEFAULT false;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_party_credit_limit') THEN
        ALTER TABLE md.party ADD CONSTRAINT ck_party_credit_limit CHECK (credit_limit >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_party_payment_terms_days') THEN
        ALTER TABLE md.party ADD CONSTRAINT ck_party_payment_terms_days CHECK (payment_terms_days >= 0);
    END IF;
END $$;

ALTER TABLE md.item
    ADD COLUMN IF NOT EXISTS default_vendor_id uuid,
    ADD COLUMN IF NOT EXISTS lead_time_days integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS reorder_point numeric(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS safety_stock numeric(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS valuation_method varchar(20) NOT NULL DEFAULT 'MOVING_AVG',
    ADD COLUMN IF NOT EXISTS standard_cost numeric(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS inventory_account_id uuid,
    ADD COLUMN IF NOT EXISTS cogs_account_id uuid,
    ADD COLUMN IF NOT EXISTS default_sales_price numeric(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sales_account_id uuid;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_item_valuation_method') THEN
        ALTER TABLE md.item ADD CONSTRAINT ck_item_valuation_method
            CHECK (valuation_method IN ('MOVING_AVG', 'STANDARD', 'FIFO'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_item_nonneg_metrics') THEN
        ALTER TABLE md.item ADD CONSTRAINT ck_item_nonneg_metrics
            CHECK (lead_time_days >= 0 AND reorder_point >= 0 AND safety_stock >= 0 AND standard_cost >= 0 AND default_sales_price >= 0);
    END IF;
END $$;
