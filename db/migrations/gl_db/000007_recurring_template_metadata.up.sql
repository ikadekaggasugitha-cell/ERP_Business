-- =============================================================================
-- gl_db 000007: Extend gl.recurring_journal_template with ledger & total metadata
-- =============================================================================

ALTER TABLE gl.recurring_journal_template
    ADD COLUMN IF NOT EXISTS name                       VARCHAR(150)  NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS financial_organization_id  UUID,
    ADD COLUMN IF NOT EXISTS ledger_id                  UUID,
    ADD COLUMN IF NOT EXISTS fiscal_period_id           UUID,
    ADD COLUMN IF NOT EXISTS currency_code              VARCHAR(3)    NOT NULL DEFAULT 'IDR',
    ADD COLUMN IF NOT EXISTS exchange_rate              NUMERIC(20,8) NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS total_debit                NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_credit               NUMERIC(20,4) NOT NULL DEFAULT 0;
