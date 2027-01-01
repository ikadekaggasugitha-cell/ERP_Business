DROP TABLE IF EXISTS inv.qm_capa_notification;
DROP TABLE IF EXISTS inv.qm_certificate;
DROP TABLE IF EXISTS inv.special_stock_balance;
DROP TABLE IF EXISTS inv.pick_wave_line;
DROP TABLE IF EXISTS inv.pick_wave;
DROP TABLE IF EXISTS inv.serial_number;
DROP TABLE IF EXISTS inv.handling_unit;
ALTER TABLE inv.inspection_plan
    DROP COLUMN IF EXISTS consecutive_passed,
    DROP COLUMN IF EXISTS skip_interval,
    DROP COLUMN IF EXISTS skip_lot_enabled;
