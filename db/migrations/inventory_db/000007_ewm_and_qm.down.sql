DROP TRIGGER IF EXISTS touch_row ON inv.inspection_lot;
DROP TRIGGER IF EXISTS touch_row ON inv.inspection_plan;
DROP TRIGGER IF EXISTS touch_row ON inv.stock_batch;
DROP TRIGGER IF EXISTS touch_row ON inv.storage_bin;
DROP TABLE IF EXISTS inv.inspection_lot;
DROP TABLE IF EXISTS inv.inspection_plan;
DROP TABLE IF EXISTS inv.stock_batch;
DROP TABLE IF EXISTS inv.storage_bin;
