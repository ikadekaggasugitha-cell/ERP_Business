-- ap_db 000006: Add optional purchase_order_ref link column on ap.ap_invoice for P2P Document Flow
ALTER TABLE ap.ap_invoice
    ADD COLUMN IF NOT EXISTS purchase_order_ref VARCHAR(100);

CREATE INDEX IF NOT EXISTS idx_ap_invoice_po_ref ON ap.ap_invoice (organization_id, purchase_order_ref) WHERE purchase_order_ref IS NOT NULL;
