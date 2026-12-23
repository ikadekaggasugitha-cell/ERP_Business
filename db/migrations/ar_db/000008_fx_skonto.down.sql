ALTER TABLE ar.ar_invoice DROP CONSTRAINT IF EXISTS ck_ar_invoice_exchange_rate;
ALTER TABLE ar.ar_invoice DROP COLUMN IF EXISTS exchange_rate;
ALTER TABLE ar.ar_receipt_allocation DROP CONSTRAINT IF EXISTS ck_ar_receipt_allocation_discount_amount;
ALTER TABLE ar.ar_receipt_allocation DROP COLUMN IF EXISTS discount_amount;
