-- ar_db 000006: Add optional delivery_ref link column on ar.ar_invoice for O2C Document Flow
ALTER TABLE ar.ar_invoice
    ADD COLUMN IF NOT EXISTS delivery_ref VARCHAR(100);

CREATE INDEX IF NOT EXISTS idx_ar_invoice_delivery_ref ON ar.ar_invoice (organization_id, delivery_ref) WHERE delivery_ref IS NOT NULL;
