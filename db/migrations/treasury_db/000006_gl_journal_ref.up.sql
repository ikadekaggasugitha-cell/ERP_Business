-- treasury_db 000006: Add optional gl_journal_ref link column on trs.payment for Document Flow
ALTER TABLE trs.payment
    ADD COLUMN IF NOT EXISTS gl_journal_ref VARCHAR(50);

CREATE INDEX IF NOT EXISTS idx_trs_payment_gl_ref ON trs.payment (organization_id, gl_journal_ref) WHERE gl_journal_ref IS NOT NULL;
