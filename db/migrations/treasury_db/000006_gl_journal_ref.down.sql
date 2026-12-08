DROP INDEX IF EXISTS trs.idx_trs_payment_gl_ref;
ALTER TABLE trs.payment DROP COLUMN IF EXISTS gl_journal_ref;
