-- =============================================================================
-- ap_db 000008: Realized FX & Cash Discount (Skonto) fields
-- =============================================================================

ALTER TABLE ap.ap_invoice
    ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(20,8) NOT NULL DEFAULT 1;

ALTER TABLE ap.ap_payment_allocation
    ADD COLUMN IF NOT EXISTS discount_amount NUMERIC(20,4) NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_ap_invoice_exchange_rate') THEN
        ALTER TABLE ap.ap_invoice
            ADD CONSTRAINT ck_ap_invoice_exchange_rate CHECK (exchange_rate > 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_ap_payment_allocation_discount_amount') THEN
        ALTER TABLE ap.ap_payment_allocation
            ADD CONSTRAINT ck_ap_payment_allocation_discount_amount CHECK (discount_amount >= 0);
    END IF;
END $$;
