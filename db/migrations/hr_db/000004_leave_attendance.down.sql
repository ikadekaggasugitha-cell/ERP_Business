DROP TRIGGER IF EXISTS touch_row ON hr.attendance_log;
DROP TRIGGER IF EXISTS touch_row ON hr.leave_request;
DROP POLICY IF EXISTS scope_isolation ON hr.attendance_log;
DROP POLICY IF EXISTS scope_isolation ON hr.leave_request;
DROP TABLE IF EXISTS hr.attendance_log;
DROP TABLE IF EXISTS hr.leave_request;
