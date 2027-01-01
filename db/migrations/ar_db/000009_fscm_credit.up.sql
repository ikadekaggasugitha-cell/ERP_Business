-- ar_db 000009 — FSCM Credit Management (credit account & blocked documents)

CREATE TABLE IF NOT EXISTS ar.credit_account (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    customer_id        uuid          NOT NULL,
    credit_control_area varchar(20)  NOT NULL DEFAULT 'DEFAULT',
    credit_limit       numeric(20,4) NOT NULL DEFAULT 0 CHECK (credit_limit >= 0),
    currency_code      varchar(3)    NOT NULL DEFAULT 'IDR',
    risk_category      varchar(15)   NOT NULL DEFAULT 'Low' CHECK (risk_category IN ('Low', 'Medium', 'High')),
    status             varchar(20)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Blocked')),
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_ar_credit_account PRIMARY KEY (id),
    CONSTRAINT uq_ar_credit_account UNIQUE (organization_id, customer_id, credit_control_area)
);

CREATE INDEX IF NOT EXISTS idx_ar_credit_account_org
    ON ar.credit_account (organization_id, customer_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS ar.credit_blocked_document (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    credit_control_area varchar(20)   NOT NULL DEFAULT 'DEFAULT',
    customer_id         uuid          NOT NULL,
    source_service      varchar(30)   NOT NULL DEFAULT 'sales-service',
    document_type       varchar(30)   NOT NULL CHECK (document_type IN ('SalesOrder', 'Delivery')),
    document_id         uuid          NOT NULL,
    document_no         varchar(80)   NOT NULL,
    exposure_amount     numeric(20,4) NOT NULL DEFAULT 0 CHECK (exposure_amount >= 0),
    currency_code       varchar(3)    NOT NULL DEFAULT 'IDR',
    block_reason        text          NOT NULL DEFAULT '',
    status              varchar(20)   NOT NULL DEFAULT 'Blocked' CHECK (status IN ('Blocked', 'Released', 'Cancelled')),
    released_by         uuid,
    released_at         timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    CONSTRAINT pk_ar_credit_blocked_document PRIMARY KEY (id),
    CONSTRAINT uq_ar_credit_blocked_document UNIQUE (organization_id, source_service, document_type, document_id)
);

CREATE INDEX IF NOT EXISTS idx_ar_credit_blocked_doc_status
    ON ar.credit_blocked_document (organization_id, customer_id, status) WHERE deleted_at IS NULL;

ALTER TABLE ar.credit_account ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON ar.credit_account;
CREATE POLICY scope_isolation ON ar.credit_account
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE ar.credit_blocked_document ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON ar.credit_blocked_document;
CREATE POLICY scope_isolation ON ar.credit_blocked_document
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON ar.credit_account;
CREATE TRIGGER touch_row BEFORE UPDATE ON ar.credit_account FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON ar.credit_blocked_document;
CREATE TRIGGER touch_row BEFORE UPDATE ON ar.credit_blocked_document FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
