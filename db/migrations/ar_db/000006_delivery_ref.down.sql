DROP INDEX IF EXISTS ar.idx_ar_invoice_delivery_ref;
ALTER TABLE ar.ar_invoice DROP COLUMN IF EXISTS delivery_ref;
