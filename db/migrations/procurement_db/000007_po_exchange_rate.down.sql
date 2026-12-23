ALTER TABLE po.purchase_order DROP CONSTRAINT IF EXISTS ck_po_purchase_order_exchange_rate;
ALTER TABLE po.purchase_order DROP COLUMN IF EXISTS exchange_rate;
