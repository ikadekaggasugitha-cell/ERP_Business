-- =============================================================================
-- consolidation_db 000006: Persist IC elimination, NCI, and CTA totals on cons.consolidation_run
-- =============================================================================

ALTER TABLE cons.consolidation_run
    ADD COLUMN IF NOT EXISTS ic_elimination_total  NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS nci_equity_total      NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS nci_net_income_total  NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cta_reserve_total     NUMERIC(20,4) NOT NULL DEFAULT 0;
