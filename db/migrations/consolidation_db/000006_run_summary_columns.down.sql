ALTER TABLE cons.consolidation_run
    DROP COLUMN IF EXISTS cta_reserve_total,
    DROP COLUMN IF EXISTS nci_net_income_total,
    DROP COLUMN IF EXISTS nci_equity_total,
    DROP COLUMN IF EXISTS ic_elimination_total;
