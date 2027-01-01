DROP TABLE IF EXISTS so.billing_plan;
DROP TABLE IF EXISTS so.condition_contract;
ALTER TABLE so.sales_order
    DROP COLUMN IF EXISTS vendor_id,
    DROP COLUMN IF EXISTS ship_to_customer_id,
    DROP COLUMN IF EXISTS order_type;
