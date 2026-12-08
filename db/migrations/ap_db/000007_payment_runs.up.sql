-- =============================================================================
-- ap_db 000007: AP Payment Run Proposal (F110) & Batch Execution
-- =============================================================================

CREATE TABLE IF NOT EXISTS ap.payment_run (
    id              UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id UUID          NOT NULL,
    run_no          VARCHAR(50)   NOT NULL,
    run_date        DATE          NOT NULL,
    due_date_cutoff DATE          NOT NULL,
    bank_account_id UUID,
    currency_code   VARCHAR(3)    NOT NULL DEFAULT 'IDR',
    status          VARCHAR(20)   NOT NULL DEFAULT 'Proposal',
    total_amount    NUMERIC(20,4) NOT NULL DEFAULT 0,
    invoice_count   INTEGER       NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by      UUID          NOT NULL,
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by      UUID,
    deleted_at      TIMESTAMPTZ,
    row_version     INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_ap_payment_run PRIMARY KEY (id),
    CONSTRAINT uq_ap_payment_run_no UNIQUE (organization_id, run_no),
    CONSTRAINT ck_ap_payment_run_status CHECK (status IN ('Proposal', 'Approved', 'Executed', 'Cancelled'))
);

CREATE TABLE IF NOT EXISTS ap.payment_run_item (
    id              UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id UUID          NOT NULL,
    payment_run_id  UUID          NOT NULL REFERENCES ap.payment_run (id) ON DELETE CASCADE,
    ap_invoice_id   UUID          NOT NULL,
    invoice_date    DATE          NOT NULL,
    invoice_no      VARCHAR(50)   NOT NULL,
    vendor_id       UUID          NOT NULL,
    due_date        DATE          NOT NULL,
    pay_amount      NUMERIC(20,4) NOT NULL DEFAULT 0,
    selected        BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by      UUID          NOT NULL,
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by      UUID,
    deleted_at      TIMESTAMPTZ,
    row_version     INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_ap_payment_run_item PRIMARY KEY (id),
    CONSTRAINT uq_ap_payment_run_item UNIQUE (payment_run_id, ap_invoice_id)
);

CREATE INDEX IF NOT EXISTS idx_ap_payment_run_date ON ap.payment_run (organization_id, run_date DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_ap_payment_run_item_run ON ap.payment_run_item (payment_run_id) WHERE deleted_at IS NULL;

ALTER TABLE ap.payment_run      ENABLE ROW LEVEL SECURITY;
ALTER TABLE ap.payment_run_item ENABLE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'ap' AND tablename = 'payment_run' AND policyname = 'scope_isolation') THEN
        CREATE POLICY scope_isolation ON ap.payment_run
            USING (organization_id = ANY (public.current_org_scope()))
            WITH CHECK (organization_id = ANY (public.current_org_scope()));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'ap' AND tablename = 'payment_run_item' AND policyname = 'scope_isolation') THEN
        CREATE POLICY scope_isolation ON ap.payment_run_item
            USING (organization_id = ANY (public.current_org_scope()))
            WITH CHECK (organization_id = ANY (public.current_org_scope()));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'ap' AND c.relname = 'payment_run' AND t.tgname = 'touch_row') THEN
        CREATE TRIGGER touch_row BEFORE UPDATE ON ap.payment_run FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'ap' AND c.relname = 'payment_run_item' AND t.tgname = 'touch_row') THEN
        CREATE TRIGGER touch_row BEFORE UPDATE ON ap.payment_run_item FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
    END IF;
END $$;
