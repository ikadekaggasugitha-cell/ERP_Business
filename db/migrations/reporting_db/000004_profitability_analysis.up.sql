-- reporting_db — CO-PA Margin Analysis projection table (Gelombang 4 Fase 4C).
CREATE TABLE IF NOT EXISTS rpt.margin_analysis (
    id                 UUID           NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID           NOT NULL,
    period_year        INTEGER        NOT NULL,
    period_month       INTEGER        NOT NULL,
    profit_center_code VARCHAR(50)    NOT NULL DEFAULT 'DEFAULT',
    customer_id        UUID,
    item_code          VARCHAR(50)    NOT NULL DEFAULT 'ALL',
    revenue_amount     NUMERIC(20, 4) NOT NULL DEFAULT 0,
    cogs_amount        NUMERIC(20, 4) NOT NULL DEFAULT 0,
    freight_cost       NUMERIC(20, 4) NOT NULL DEFAULT 0,
    gross_margin       NUMERIC(20, 4) NOT NULL DEFAULT 0,
    margin_pct         NUMERIC(10, 2) NOT NULL DEFAULT 0,
    refreshed_at       TIMESTAMPTZ    NOT NULL DEFAULT now(),
    CONSTRAINT pk_margin_analysis PRIMARY KEY (id),
    CONSTRAINT uq_margin_analysis UNIQUE (organization_id, period_year, period_month, profit_center_code, customer_id, item_code)
);

CREATE INDEX IF NOT EXISTS idx_margin_analysis_period
    ON rpt.margin_analysis (organization_id, period_year DESC, period_month DESC, profit_center_code);

ALTER TABLE rpt.margin_analysis ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS scope_isolation ON rpt.margin_analysis;
CREATE POLICY scope_isolation ON rpt.margin_analysis
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));
