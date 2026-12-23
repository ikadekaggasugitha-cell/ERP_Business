ALTER TABLE ap.ap_invoice DROP CONSTRAINT IF EXISTS ck_ap_invoice_exchange_rate;
ALTER TABLE ap.ap_invoice DROP COLUMN IF EXISTS exchange_rate;
ALTER TABLE ap.ap_payment_allocation DROP CONSTRAINT IF EXISTS ck_ap_payment_allocation_discount_amount;
ALTER TABLE ap.ap_payment_allocation DROP COLUMN IF EXISTS discount_amount;
