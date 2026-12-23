ALTER TABLE trs.payment DROP CONSTRAINT IF EXISTS ck_trs_payment_exchange_rate;
ALTER TABLE trs.payment DROP COLUMN IF EXISTS exchange_rate;
ALTER TABLE trs.payment_allocation DROP CONSTRAINT IF EXISTS ck_trs_payment_allocation_discount_amount;
ALTER TABLE trs.payment_allocation DROP COLUMN IF EXISTS discount_amount;
