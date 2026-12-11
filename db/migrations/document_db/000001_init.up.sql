-- =============================================================================
-- document_db — Document Management System / DMS (SVC-031)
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

CREATE SCHEMA IF NOT EXISTS dms;

CREATE TABLE dms.document_object (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    document_no      VARCHAR(60)  NOT NULL,
    title            VARCHAR(200) NOT NULL,
    category         VARCHAR(60)  NOT NULL DEFAULT 'General',
    mime_type        VARCHAR(120) NOT NULL DEFAULT 'application/octet-stream',
    size_bytes       BIGINT       NOT NULL DEFAULT 0,
    checksum_sha256  VARCHAR(64),
    storage_bucket   VARCHAR(100) NOT NULL DEFAULT 'erp-documents',
    storage_key      VARCHAR(400) NOT NULL,
    current_version  INTEGER      NOT NULL DEFAULT 1,
    status           VARCHAR(30)  NOT NULL DEFAULT 'Active',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_document_object PRIMARY KEY (id),
    CONSTRAINT uq_document_no UNIQUE (organization_id, document_no)
);

CREATE TABLE dms.document_version (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    document_id      UUID         NOT NULL REFERENCES dms.document_object(id) ON DELETE CASCADE,
    version_no       INTEGER      NOT NULL,
    storage_key      VARCHAR(400) NOT NULL,
    mime_type        VARCHAR(120) NOT NULL DEFAULT 'application/octet-stream',
    size_bytes       BIGINT       NOT NULL DEFAULT 0,
    checksum_sha256  VARCHAR(64),
    change_note      TEXT,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_document_version PRIMARY KEY (id),
    CONSTRAINT uq_document_version UNIQUE (document_id, version_no)
);

CREATE TABLE dms.entity_attachment_link (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    document_id      UUID         NOT NULL REFERENCES dms.document_object(id) ON DELETE CASCADE,
    entity_type      VARCHAR(80)  NOT NULL,
    entity_id        UUID         NOT NULL,
    label            VARCHAR(150),
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_entity_attachment_link PRIMARY KEY (id),
    CONSTRAINT uq_entity_attachment UNIQUE (organization_id, document_id, entity_type, entity_id)
);

CREATE TABLE dms.retention_policy (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    category         VARCHAR(60)  NOT NULL,
    retain_days      INTEGER      NOT NULL DEFAULT 2555,
    legal_hold       BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_retention_policy PRIMARY KEY (id),
    CONSTRAINT uq_retention_category UNIQUE (organization_id, category)
);

CREATE INDEX idx_document_org_status ON dms.document_object (organization_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_doc_version_doc     ON dms.document_version (document_id, version_no);
CREATE INDEX idx_attachment_entity   ON dms.entity_attachment_link (organization_id, entity_type, entity_id) WHERE deleted_at IS NULL;

ALTER TABLE dms.document_object        ENABLE ROW LEVEL SECURITY;
ALTER TABLE dms.document_version       ENABLE ROW LEVEL SECURITY;
ALTER TABLE dms.entity_attachment_link ENABLE ROW LEVEL SECURITY;
ALTER TABLE dms.retention_policy       ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON dms.document_object        USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON dms.document_version       USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON dms.entity_attachment_link USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON dms.retention_policy       USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON dms.document_object        FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON dms.document_version       FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON dms.entity_attachment_link FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON dms.retention_policy       FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

CREATE TABLE dms.outbox (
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
CREATE INDEX idx_outbox_unpublished ON dms.outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE dms.processed_event (
    event_id      UUID         NOT NULL,
    event_type    VARCHAR(150) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT pk_processed_event PRIMARY KEY (event_id)
);
