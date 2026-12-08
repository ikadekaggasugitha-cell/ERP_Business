DROP INDEX IF EXISTS ap.idx_ap_invoice_po_ref;
ALTER TABLE ap.ap_invoice DROP COLUMN IF EXISTS purchase_order_ref;
