ALTER TABLE audit.audit_log
    ADD COLUMN IF NOT EXISTS prev_hash CHAR(64),
    ADD COLUMN IF NOT EXISTS row_hash  CHAR(64);
