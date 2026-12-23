-- =============================================================================
-- treasury_db 000007: Realized FX & Cash Discount (Skonto) fields
-- =============================================================================

ALTER TABLE trs.payment
    ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(20,8) NOT NULL DEFAULT 1;

ALTER TABLE trs.payment_allocation
    ADD COLUMN IF NOT EXISTS discount_amount NUMERIC(20,4) NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_trs_payment_exchange_rate') THEN
        ALTER TABLE trs.payment
            ADD CONSTRAINT ck_trs_payment_exchange_rate CHECK (exchange_rate > 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_trs_payment_allocation_discount_amount') THEN
        ALTER TABLE trs.payment_allocation
            ADD CONSTRAINT ck_trs_payment_allocation_discount_amount CHECK (discount_amount >= 0);
    END IF;
END $$;
