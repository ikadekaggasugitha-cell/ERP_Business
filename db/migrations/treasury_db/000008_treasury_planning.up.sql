-- =============================================================================
-- treasury_db 000008 — Treasury (TRM): Cash Flow Forecast, Loan
-- Contracts & FX Hedge Contracts
-- =============================================================================

CREATE TABLE IF NOT EXISTS trs.cash_forecast_line (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    source_type      varchar(20)   NOT NULL
        CHECK (source_type IN ('PO', 'SO', 'AP', 'AR', 'PAYMENT', 'LOAN', 'OTHER')),
    source_ref       varchar(100)  NOT NULL,
    direction        varchar(10)   NOT NULL CHECK (direction IN ('Inflow', 'Outflow')),
    amount           numeric(20,4) NOT NULL CHECK (amount > 0),
    currency_code    varchar(3)    NOT NULL DEFAULT 'IDR',
    expected_date    date          NOT NULL,
    status           varchar(20)   NOT NULL DEFAULT 'Open'
        CHECK (status IN ('Open', 'Settled', 'Cancelled')),
    description      text,
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_cash_forecast_line PRIMARY KEY (id),
    CONSTRAINT uq_cash_forecast_line_source UNIQUE (organization_id, source_type, source_ref)
);

CREATE INDEX IF NOT EXISTS idx_cash_forecast_line_org_date
    ON trs.cash_forecast_line (organization_id, expected_date) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS trs.loan_contract (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    loan_no           varchar(50)   NOT NULL,
    lender_name       varchar(150)  NOT NULL,
    principal_amount  numeric(20,4) NOT NULL CHECK (principal_amount > 0),
    currency_code     varchar(3)    NOT NULL DEFAULT 'IDR',
    interest_rate     numeric(10,4) NOT NULL DEFAULT 0 CHECK (interest_rate >= 0),
    term_months       integer       NOT NULL CHECK (term_months > 0),
    start_date        date          NOT NULL,
    maturity_date     date          NOT NULL,
    payment_frequency varchar(20)   NOT NULL DEFAULT 'Monthly'
        CHECK (payment_frequency IN ('Monthly', 'Quarterly', 'Bullet')),
    status            varchar(20)   NOT NULL DEFAULT 'Active'
        CHECK (status IN ('Active', 'Closed', 'Draft')),
    notes             text,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_loan_contract PRIMARY KEY (id),
    CONSTRAINT uq_loan_contract_no UNIQUE (organization_id, loan_no),
    CONSTRAINT ck_loan_contract_dates CHECK (maturity_date >= start_date)
);

CREATE INDEX IF NOT EXISTS idx_loan_contract_org_status
    ON trs.loan_contract (organization_id, status) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS trs.fx_hedge_contract (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    hedge_no         varchar(50)   NOT NULL,
    hedge_type       varchar(20)   NOT NULL
        CHECK (hedge_type IN ('Forward', 'Swap', 'Option')),
    currency_pair    varchar(10)   NOT NULL,
    notional_amount  numeric(20,4) NOT NULL CHECK (notional_amount > 0),
    contracted_rate  numeric(20,6) NOT NULL CHECK (contracted_rate > 0),
    settlement_date  date          NOT NULL,
    counterparty     varchar(150)  NOT NULL,
    status           varchar(20)   NOT NULL DEFAULT 'Active'
        CHECK (status IN ('Active', 'Settled', 'Cancelled')),
    notes            text,
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_fx_hedge_contract PRIMARY KEY (id),
    CONSTRAINT uq_fx_hedge_contract_no UNIQUE (organization_id, hedge_no)
);

CREATE INDEX IF NOT EXISTS idx_fx_hedge_contract_org_status
    ON trs.fx_hedge_contract (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE trs.cash_forecast_line ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON trs.cash_forecast_line;
CREATE POLICY scope_isolation ON trs.cash_forecast_line
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE trs.loan_contract ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON trs.loan_contract;
CREATE POLICY scope_isolation ON trs.loan_contract
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE trs.fx_hedge_contract ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON trs.fx_hedge_contract;
CREATE POLICY scope_isolation ON trs.fx_hedge_contract
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON trs.cash_forecast_line;
CREATE TRIGGER touch_row BEFORE UPDATE ON trs.cash_forecast_line
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON trs.loan_contract;
CREATE TRIGGER touch_row BEFORE UPDATE ON trs.loan_contract
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON trs.fx_hedge_contract;
CREATE TRIGGER touch_row BEFORE UPDATE ON trs.fx_hedge_contract
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
