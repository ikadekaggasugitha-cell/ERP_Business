DROP TRIGGER IF EXISTS touch_row ON so.sales_quotation_line;
DROP TRIGGER IF EXISTS touch_row ON so.sales_quotation;
DROP POLICY IF EXISTS scope_isolation ON so.sales_quotation_line;
DROP POLICY IF EXISTS scope_isolation ON so.sales_quotation;
ALTER TABLE so.sales_order DROP COLUMN IF EXISTS quotation_id;
DROP TABLE IF EXISTS so.sales_quotation_line;
DROP TABLE IF EXISTS so.sales_quotation;
