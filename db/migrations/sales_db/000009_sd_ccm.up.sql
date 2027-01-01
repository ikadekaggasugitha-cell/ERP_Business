-- sales_db 000009 — SD: Condition Contract (CCM), Billing Plan, Drop-Ship

ALTER TABLE so.sales_order
    ADD COLUMN IF NOT EXISTS order_type          varchar(20) NOT NULL DEFAULT 'Standard',
    ADD COLUMN IF NOT EXISTS ship_to_customer_id uuid,
    ADD COLUMN IF NOT EXISTS vendor_id           uuid;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_so_order_type') THEN
        ALTER TABLE so.sales_order ADD CONSTRAINT ck_so_order_type
            CHECK (order_type IN ('Standard', 'DropShip', 'ThirdParty'));
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS so.condition_contract (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    contract_no         varchar(50)   NOT NULL,
    name                varchar(150)  NOT NULL,
    customer_id         uuid          NOT NULL,
    condition_type      varchar(20)   NOT NULL CHECK (condition_type IN ('Rebate', 'Royalty')),
    item_id             uuid,
    rate_pct            numeric(12,6) NOT NULL CHECK (rate_pct >= 0),
    valid_from          date          NOT NULL,
    valid_to            date,
    settlement_basis    varchar(20)   NOT NULL DEFAULT 'NetSales' CHECK (settlement_basis IN ('NetSales', 'GrossSales', 'Quantity')),
    settled_base_amount numeric(20,4) NOT NULL DEFAULT 0 CHECK (settled_base_amount >= 0),
    settled_amount      numeric(20,4) NOT NULL DEFAULT 0 CHECK (settled_amount >= 0),
    currency_code       varchar(3)    NOT NULL DEFAULT 'IDR',
    status              varchar(20)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Settled', 'Expired')),
    settled_at          timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_so_condition_contract PRIMARY KEY (id),
    CONSTRAINT uq_so_condition_contract_no UNIQUE (organization_id, contract_no),
    CONSTRAINT ck_so_condition_contract_dates CHECK (valid_to IS NULL OR valid_to >= valid_from)
);

CREATE INDEX IF NOT EXISTS idx_so_condition_contract_active
    ON so.condition_contract (organization_id, customer_id, status) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS so.billing_plan (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    plan_no            varchar(50)   NOT NULL,
    sales_order_id     uuid          NOT NULL REFERENCES so.sales_order (id),
    customer_id        uuid          NOT NULL,
    total_amount       numeric(20,4) NOT NULL CHECK (total_amount >= 0),
    installment_count  integer       NOT NULL CHECK (installment_count BETWEEN 1 AND 60),
    frequency          varchar(20)   NOT NULL DEFAULT 'Monthly' CHECK (frequency IN ('Monthly', 'Quarterly', 'SemiAnnual', 'Annual')),
    start_date         date          NOT NULL,
    end_date           date,
    currency_code      varchar(3)    NOT NULL DEFAULT 'IDR',
    status             varchar(20)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Completed', 'Cancelled')),
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_so_billing_plan PRIMARY KEY (id),
    CONSTRAINT uq_so_billing_plan_no UNIQUE (organization_id, plan_no)
);

CREATE INDEX IF NOT EXISTS idx_so_billing_plan_order
    ON so.billing_plan (sales_order_id) WHERE deleted_at IS NULL;

ALTER TABLE so.condition_contract ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON so.condition_contract;
CREATE POLICY scope_isolation ON so.condition_contract
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE so.billing_plan ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON so.billing_plan;
CREATE POLICY scope_isolation ON so.billing_plan
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON so.condition_contract;
CREATE TRIGGER touch_row BEFORE UPDATE ON so.condition_contract FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON so.billing_plan;
CREATE TRIGGER touch_row BEFORE UPDATE ON so.billing_plan FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
