DROP TABLE IF EXISTS mfg.capacity_schedule;
DROP TABLE IF EXISTS mfg.repetitive_order;
DROP TABLE IF EXISTS mfg.bom_co_product;

ALTER TABLE mfg.routing_step
    DROP COLUMN IF EXISTS external_lead_days,
    DROP COLUMN IF EXISTS external_price,
    DROP COLUMN IF EXISTS external_vendor_id,
    DROP COLUMN IF EXISTS is_external;

ALTER TABLE mfg.work_order
    DROP COLUMN IF EXISTS scheduled_end,
    DROP COLUMN IF EXISTS scheduled_start,
    DROP COLUMN IF EXISTS backflush,
    DROP COLUMN IF EXISTS pegged_customer_id,
    DROP COLUMN IF EXISTS sales_order_line_id,
    DROP COLUMN IF EXISTS sales_order_id,
    DROP COLUMN IF EXISTS order_type;
