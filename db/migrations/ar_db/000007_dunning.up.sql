-- =============================================================================
-- ar_db 000007: AR Dunning Runs & Dunning Notices
-- =============================================================================

CREATE TABLE IF NOT EXISTS ar.dunning_run (
    id                   UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id      UUID          NOT NULL,
    run_no               VARCHAR(50)   NOT NULL,
    run_date             DATE          NOT NULL,
    status               VARCHAR(20)   NOT NULL DEFAULT 'Draft',
    total_notices        INTEGER       NOT NULL DEFAULT 0,
    total_overdue_amount NUMERIC(20,4) NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by           UUID          NOT NULL,
    updated_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by           UUID,
    deleted_at           TIMESTAMPTZ,
    row_version          INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_ar_dunning_run PRIMARY KEY (id),
    CONSTRAINT uq_ar_dunning_run_no UNIQUE (organization_id, run_no),
    CONSTRAINT ck_ar_dunning_run_status CHECK (status IN ('Draft', 'Sent', 'Closed'))
);

CREATE TABLE IF NOT EXISTS ar.dunning_notice (
    id              UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id UUID          NOT NULL,
    dunning_run_id  UUID          NOT NULL REFERENCES ar.dunning_run (id) ON DELETE CASCADE,
    customer_id     UUID          NOT NULL,
    ar_invoice_id   UUID          NOT NULL,
    invoice_no      VARCHAR(50)   NOT NULL,
    due_date        DATE          NOT NULL,
    days_overdue    INTEGER       NOT NULL,
    dunning_level   INTEGER       NOT NULL,
    overdue_amount  NUMERIC(20,4) NOT NULL DEFAULT 0,
    currency_code   VARCHAR(3)    NOT NULL DEFAULT 'IDR',
    status          VARCHAR(20)   NOT NULL DEFAULT 'Open',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by      UUID          NOT NULL,
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by      UUID,
    deleted_at      TIMESTAMPTZ,
    row_version     INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_ar_dunning_notice PRIMARY KEY (id),
    CONSTRAINT ck_ar_dunning_level CHECK (dunning_level IN (1, 2, 3)),
    CONSTRAINT ck_ar_dunning_notice_status CHECK (status IN ('Open', 'Sent', 'Cleared'))
);

CREATE INDEX IF NOT EXISTS idx_ar_dunning_run_date ON ar.dunning_run (organization_id, run_date DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_ar_dunning_notice_run ON ar.dunning_notice (dunning_run_id) WHERE deleted_at IS NULL;

ALTER TABLE ar.dunning_run    ENABLE ROW LEVEL SECURITY;
ALTER TABLE ar.dunning_notice ENABLE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'ar' AND tablename = 'dunning_run' AND policyname = 'scope_isolation') THEN
        CREATE POLICY scope_isolation ON ar.dunning_run
            USING (organization_id = ANY (public.current_org_scope()))
            WITH CHECK (organization_id = ANY (public.current_org_scope()));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'ar' AND tablename = 'dunning_notice' AND policyname = 'scope_isolation') THEN
        CREATE POLICY scope_isolation ON ar.dunning_notice
            USING (organization_id = ANY (public.current_org_scope()))
            WITH CHECK (organization_id = ANY (public.current_org_scope()));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'ar' AND c.relname = 'dunning_run' AND t.tgname = 'touch_row') THEN
        CREATE TRIGGER touch_row BEFORE UPDATE ON ar.dunning_run FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'ar' AND c.relname = 'dunning_notice' AND t.tgname = 'touch_row') THEN
        CREATE TRIGGER touch_row BEFORE UPDATE ON ar.dunning_notice FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
    END IF;
END $$;
