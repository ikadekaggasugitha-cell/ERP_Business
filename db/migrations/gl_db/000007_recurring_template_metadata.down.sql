ALTER TABLE gl.recurring_journal_template
    DROP COLUMN IF EXISTS total_credit,
    DROP COLUMN IF EXISTS total_debit,
    DROP COLUMN IF EXISTS exchange_rate,
    DROP COLUMN IF EXISTS currency_code,
    DROP COLUMN IF EXISTS fiscal_period_id,
    DROP COLUMN IF EXISTS ledger_id,
    DROP COLUMN IF EXISTS financial_organization_id,
    DROP COLUMN IF EXISTS name;
