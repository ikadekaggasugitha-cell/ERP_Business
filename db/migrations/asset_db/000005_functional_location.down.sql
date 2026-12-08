ALTER TABLE ast.asset DROP COLUMN IF EXISTS functional_location_id;
DROP TRIGGER IF EXISTS touch_row ON ast.functional_location;
DROP TABLE IF EXISTS ast.functional_location;
