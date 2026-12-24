-- =============================================================================
-- migration_db — Data Migration Cockpit / LTMC (SVC-034)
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

CREATE SCHEMA IF NOT EXISTS mig;

CREATE TABLE mig.migration_project (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    code             VARCHAR(60)  NOT NULL,
    name             VARCHAR(200) NOT NULL,
    description      TEXT         NOT NULL DEFAULT '',
    source_type      VARCHAR(30)  NOT NULL DEFAULT 'CSV', -- CSV | JSON | API
    status           VARCHAR(20)  NOT NULL DEFAULT 'Draft', -- Draft | Active | Locked | Archived
    metadata         JSONB        NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_migration_project PRIMARY KEY (id),
    CONSTRAINT uq_migration_project_code UNIQUE (organization_id, code),
    CONSTRAINT uq_migration_project_org_id UNIQUE (organization_id, id)
);

CREATE TABLE mig.migration_object_mapping (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    project_id       UUID         NOT NULL,
    object_type      VARCHAR(60)  NOT NULL, -- CoA | BusinessPartner | Material | Stock | AR | AP | FixedAsset
    source_object    VARCHAR(120) NOT NULL DEFAULT '',
    target_object    VARCHAR(120) NOT NULL,
    mapping_config   JSONB        NOT NULL DEFAULT '{}'::jsonb,
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_migration_object_mapping PRIMARY KEY (id),
    CONSTRAINT uq_migration_object_mapping UNIQUE (organization_id, project_id, object_type),
    CONSTRAINT uq_migration_object_mapping_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_migration_object_mapping_project FOREIGN KEY (organization_id, project_id)
        REFERENCES mig.migration_project (organization_id, id)
);

CREATE TABLE mig.staging_batch (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    project_id       UUID         NOT NULL,
    mapping_id       UUID         NOT NULL,
    batch_no         VARCHAR(60)  NOT NULL,
    status           VARCHAR(20)  NOT NULL DEFAULT 'Uploaded', -- Uploaded | Validated | Simulated | Executed
    source_format    VARCHAR(20)  NOT NULL DEFAULT 'JSON', -- JSON | CSV
    row_count        INTEGER      NOT NULL DEFAULT 0,
    valid_count      INTEGER      NOT NULL DEFAULT 0,
    error_count      INTEGER      NOT NULL DEFAULT 0,
    warning_count    INTEGER      NOT NULL DEFAULT 0,
    summary          JSONB        NOT NULL DEFAULT '{}'::jsonb,
    uploaded_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    validated_at     TIMESTAMPTZ,
    simulated_at     TIMESTAMPTZ,
    executed_at      TIMESTAMPTZ,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_staging_batch PRIMARY KEY (id),
    CONSTRAINT uq_staging_batch_no UNIQUE (organization_id, batch_no),
    CONSTRAINT uq_staging_batch_org_id UNIQUE (organization_id, id),
    CONSTRAINT ck_staging_batch_counts CHECK (row_count >= 0 AND valid_count >= 0 AND error_count >= 0 AND warning_count >= 0),
    CONSTRAINT fk_staging_batch_project FOREIGN KEY (organization_id, project_id)
        REFERENCES mig.migration_project (organization_id, id),
    CONSTRAINT fk_staging_batch_mapping FOREIGN KEY (organization_id, mapping_id)
        REFERENCES mig.migration_object_mapping (organization_id, id)
);

CREATE TABLE mig.staging_row (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    batch_id         UUID         NOT NULL,
    row_no           INTEGER      NOT NULL,
    raw_data         JSONB        NOT NULL,
    normalized_data  JSONB        NOT NULL DEFAULT '{}'::jsonb,
    status           VARCHAR(20)  NOT NULL DEFAULT 'Pending', -- Pending | Valid | Invalid | Simulated | Imported
    error_count      INTEGER      NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    CONSTRAINT pk_staging_row PRIMARY KEY (id),
    CONSTRAINT uq_staging_row_no UNIQUE (organization_id, batch_id, row_no),
    CONSTRAINT uq_staging_row_org_id UNIQUE (organization_id, id),
    CONSTRAINT ck_staging_row_no CHECK (row_no > 0),
    CONSTRAINT ck_staging_row_error_count CHECK (error_count >= 0),
    CONSTRAINT fk_staging_row_batch FOREIGN KEY (organization_id, batch_id)
        REFERENCES mig.staging_batch (organization_id, id)
);

CREATE TABLE mig.staging_error (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    batch_id         UUID         NOT NULL,
    row_id           UUID         NOT NULL,
    row_no           INTEGER      NOT NULL,
    field            VARCHAR(120) NOT NULL DEFAULT '',
    code             VARCHAR(60)  NOT NULL,
    message          TEXT         NOT NULL,
    severity         VARCHAR(10)  NOT NULL DEFAULT 'Error', -- Error | Warning
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    CONSTRAINT pk_staging_error PRIMARY KEY (id),
    CONSTRAINT fk_staging_error_batch FOREIGN KEY (organization_id, batch_id)
        REFERENCES mig.staging_batch (organization_id, id),
    CONSTRAINT fk_staging_error_row FOREIGN KEY (organization_id, row_id)
        REFERENCES mig.staging_row (organization_id, id)
);

CREATE INDEX idx_migration_project_org_status ON mig.migration_project (organization_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_migration_object_mapping_project ON mig.migration_object_mapping (organization_id, project_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_staging_batch_org_status ON mig.staging_batch (organization_id, status, created_at DESC);
CREATE INDEX idx_staging_batch_project ON mig.staging_batch (organization_id, project_id, created_at DESC);
CREATE INDEX idx_staging_row_batch ON mig.staging_row (organization_id, batch_id, row_no);
CREATE INDEX idx_staging_error_batch ON mig.staging_error (organization_id, batch_id, row_no, created_at);

ALTER TABLE mig.migration_project       ENABLE ROW LEVEL SECURITY;
ALTER TABLE mig.migration_object_mapping ENABLE ROW LEVEL SECURITY;
ALTER TABLE mig.staging_batch           ENABLE ROW LEVEL SECURITY;
ALTER TABLE mig.staging_row             ENABLE ROW LEVEL SECURITY;
ALTER TABLE mig.staging_error           ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON mig.migration_project        USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON mig.migration_object_mapping USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON mig.staging_batch            USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON mig.staging_row              USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON mig.staging_error            USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON mig.migration_project        FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON mig.migration_object_mapping FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON mig.staging_batch            FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

CREATE TABLE mig.outbox (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type   VARCHAR(100) NOT NULL,
    aggregate_id     UUID         NOT NULL,
    event_type       VARCHAR(150) NOT NULL,
    payload          JSONB        NOT NULL,
    organization_id  UUID         NOT NULL,
    correlation_id   UUID         NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    published_at     TIMESTAMPTZ,
    CONSTRAINT pk_mig_outbox PRIMARY KEY (id)
);
CREATE INDEX idx_mig_outbox_unpublished ON mig.outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE mig.processed_event (
    event_id      UUID         NOT NULL,
    event_type    VARCHAR(150) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT pk_mig_processed_event PRIMARY KEY (event_id)
);
