-- =============================================================================
-- sales_db 000006: SD Credit Limit Check & Multi-Tier Pricing Conditions
-- =============================================================================

ALTER TABLE so.masterdata_cache
    ADD COLUMN IF NOT EXISTS credit_limit NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS is_credit_blocked BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE so.sales_order
    ADD COLUMN IF NOT EXISTS credit_check_status VARCHAR(20) NOT NULL DEFAULT 'Passed';

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_so_credit_check_status') THEN
        ALTER TABLE so.sales_order ADD CONSTRAINT ck_so_credit_check_status
            CHECK (credit_check_status IN ('Passed', 'Blocked', 'Override'));
    END IF;
END $$;

ALTER TABLE so.so_line
    ADD COLUMN IF NOT EXISTS discount_amount NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS tax_amount      NUMERIC(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS net_amount      NUMERIC(20,4) NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS so.pricing_condition (
    id              UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id UUID          NOT NULL,
    code            VARCHAR(50)   NOT NULL,
    name            VARCHAR(150)  NOT NULL,
    condition_type  VARCHAR(20)   NOT NULL,
    customer_id     UUID,
    item_id         UUID,
    min_qty         NUMERIC(20,4) NOT NULL DEFAULT 0,
    value           NUMERIC(20,4) NOT NULL DEFAULT 0,
    priority        INTEGER       NOT NULL DEFAULT 10,
    valid_from      DATE,
    valid_to        DATE,
    is_active       BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by      UUID          NOT NULL,
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by      UUID,
    deleted_at      TIMESTAMPTZ,
    row_version     INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_pricing_condition PRIMARY KEY (id),
    CONSTRAINT uq_pricing_condition_code UNIQUE (organization_id, code),
    CONSTRAINT ck_pricing_condition_type CHECK (condition_type IN ('DISCOUNT_PCT', 'DISCOUNT_AMT', 'SURCHARGE_PCT', 'TAX_PCT')),
    CONSTRAINT ck_pricing_condition_nonneg CHECK (min_qty >= 0 AND value >= 0)
);

CREATE INDEX IF NOT EXISTS idx_pricing_condition_active
    ON so.pricing_condition (organization_id, is_active, priority)
    WHERE deleted_at IS NULL;

ALTER TABLE so.pricing_condition ENABLE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'so' AND tablename = 'pricing_condition' AND policyname = 'scope_isolation'
    ) THEN
        CREATE POLICY scope_isolation ON so.pricing_condition
            USING (organization_id = ANY (public.current_org_scope()))
            WITH CHECK (organization_id = ANY (public.current_org_scope()));
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger t
        JOIN pg_class c ON c.oid = t.tgrelid
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'so' AND c.relname = 'pricing_condition' AND t.tgname = 'touch_row'
    ) THEN
        CREATE TRIGGER touch_row BEFORE UPDATE ON so.pricing_condition
            FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
    END IF;
END $$;
