DROP TRIGGER IF EXISTS touch_row ON inv.physical_count_line;
DROP TRIGGER IF EXISTS touch_row ON inv.physical_count;
DROP TABLE IF EXISTS inv.physical_count_line;
DROP TABLE IF EXISTS inv.physical_count;
