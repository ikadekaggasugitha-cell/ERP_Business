-- =============================================================================
-- procurement_db 000007: Purchase Order exchange rate field
-- =============================================================================

ALTER TABLE po.purchase_order
    ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(20,8) NOT NULL DEFAULT 1;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_po_purchase_order_exchange_rate') THEN
        ALTER TABLE po.purchase_order
            ADD CONSTRAINT ck_po_purchase_order_exchange_rate CHECK (exchange_rate > 0);
    END IF;
END $$;
