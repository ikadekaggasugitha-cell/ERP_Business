-- =============================================================================
-- output_db — Output Management / BRF+ & PDF Form Engine (SVC-032)
-- Standards DBS-001..016: RLS app.org_scope, tg_touch_row(), Outbox + Inbox.
-- golang-migrate: 000001_init.up.sql
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS btree_gin;

CREATE OR REPLACE FUNCTION public.tg_touch_row()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at  := now();
  NEW.row_version := COALESCE(OLD.row_version, 0) + 1;
  RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.current_org_scope()
RETURNS uuid[] LANGUAGE sql STABLE AS $$
  SELECT NULLIF(current_setting('app.org_scope', true), '')::uuid[];
$$;

CREATE SCHEMA IF NOT EXISTS out;

CREATE TABLE out.output_template (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    code             VARCHAR(60)  NOT NULL,
    name             VARCHAR(200) NOT NULL,
    document_type    VARCHAR(40)  NOT NULL, -- PO | Delivery | Invoice | Payslip | CoA
    output_format    VARCHAR(20)  NOT NULL DEFAULT 'PDF',
    channel          VARCHAR(20)  NOT NULL DEFAULT 'PRINT', -- PRINT | EMAIL | PORTAL
    title_template   VARCHAR(250) NOT NULL,
    body_template    TEXT         NOT NULL DEFAULT '',
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_output_template PRIMARY KEY (id),
    CONSTRAINT uq_output_template_code UNIQUE (organization_id, code),
    CONSTRAINT uq_output_template_org_id UNIQUE (organization_id, id)
);

CREATE TABLE out.determination_rule (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    document_type    VARCHAR(40)  NOT NULL,
    condition_field  VARCHAR(80)  NOT NULL DEFAULT '*',
    condition_value  VARCHAR(200) NOT NULL DEFAULT '*',
    template_id      UUID         NOT NULL,
    channel          VARCHAR(20)  NOT NULL DEFAULT 'PRINT',
    priority         INTEGER      NOT NULL DEFAULT 100,
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_determination_rule PRIMARY KEY (id),
    CONSTRAINT uq_determination_rule UNIQUE (organization_id, document_type, condition_field, condition_value, priority),
    CONSTRAINT fk_determination_rule_template FOREIGN KEY (organization_id, template_id)
        REFERENCES out.output_template (organization_id, id)
);

CREATE TABLE out.output_job (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    job_no             VARCHAR(60)  NOT NULL,
    document_type      VARCHAR(40)  NOT NULL,
    entity_id          UUID         NOT NULL,
    source_event_id    UUID,
    template_id        UUID,
    channel            VARCHAR(20)  NOT NULL DEFAULT 'PRINT',
    recipient          VARCHAR(200),
    status             VARCHAR(20)  NOT NULL DEFAULT 'Pending', -- Pending | Rendered | Dispatched | Failed
    payload            JSONB        NOT NULL DEFAULT '{}'::jsonb,
    output_document_id UUID,
    file_name          VARCHAR(200),
    storage_key        VARCHAR(400),
    mime_type          VARCHAR(120) NOT NULL DEFAULT 'application/pdf',
    size_bytes         BIGINT       NOT NULL DEFAULT 0,
    checksum_sha256    VARCHAR(64),
    reprint_count      INTEGER      NOT NULL DEFAULT 0,
    error_message      TEXT,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    deleted_at         TIMESTAMPTZ,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_output_job PRIMARY KEY (id),
    CONSTRAINT uq_output_job_no UNIQUE (organization_id, job_no),
    CONSTRAINT uq_output_job_org_id UNIQUE (organization_id, id),
    CONSTRAINT uq_output_job_source_event UNIQUE (organization_id, source_event_id),
    CONSTRAINT fk_output_job_template FOREIGN KEY (organization_id, template_id)
        REFERENCES out.output_template (organization_id, id)
);

CREATE TABLE out.output_dispatch_log (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    job_id           UUID         NOT NULL,
    action           VARCHAR(20)  NOT NULL DEFAULT 'Dispatch', -- Dispatch | Reprint
    channel          VARCHAR(20)  NOT NULL,
    recipient        VARCHAR(200),
    status           VARCHAR(20)  NOT NULL DEFAULT 'Dispatched', -- Dispatched | Failed
    error_message    TEXT,
    attempted_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    CONSTRAINT pk_output_dispatch_log PRIMARY KEY (id),
    CONSTRAINT fk_output_dispatch_job FOREIGN KEY (organization_id, job_id)
        REFERENCES out.output_job (organization_id, id)
);

CREATE INDEX idx_output_template_org_doc ON out.output_template (organization_id, document_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_determination_rule_lookup ON out.determination_rule (organization_id, document_type, priority) WHERE deleted_at IS NULL AND is_active;
CREATE INDEX idx_output_job_org_status ON out.output_job (organization_id, status, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_output_job_entity ON out.output_job (organization_id, document_type, entity_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_output_dispatch_job ON out.output_dispatch_log (organization_id, job_id, attempted_at DESC);

ALTER TABLE out.output_template      ENABLE ROW LEVEL SECURITY;
ALTER TABLE out.determination_rule   ENABLE ROW LEVEL SECURITY;
ALTER TABLE out.output_job           ENABLE ROW LEVEL SECURITY;
ALTER TABLE out.output_dispatch_log  ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON out.output_template     USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON out.determination_rule  USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON out.output_job          USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON out.output_dispatch_log USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON out.output_template    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON out.determination_rule FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON out.output_job         FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

CREATE TABLE out.outbox (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type   VARCHAR(100) NOT NULL,
    aggregate_id     UUID         NOT NULL,
    event_type       VARCHAR(150) NOT NULL,
    payload          JSONB        NOT NULL,
    organization_id  UUID         NOT NULL,
    correlation_id   UUID         NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    published_at     TIMESTAMPTZ,
    CONSTRAINT pk_outbox PRIMARY KEY (id)
);
CREATE INDEX idx_outbox_unpublished ON out.outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE out.processed_event (
    event_id      UUID         NOT NULL,
    event_type    VARCHAR(150) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT pk_processed_event PRIMARY KEY (event_id)
);
