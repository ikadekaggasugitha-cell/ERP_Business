-- schema.sql — sqlc source of truth (mirror of mig schema in db/migrations/migration_db).
CREATE SCHEMA IF NOT EXISTS mig;

CREATE TABLE mig.migration_project (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    code             VARCHAR(60)  NOT NULL,
    name             VARCHAR(200) NOT NULL,
    description      TEXT         NOT NULL DEFAULT '',
    source_type      VARCHAR(30)  NOT NULL DEFAULT 'CSV',
    status           VARCHAR(20)  NOT NULL DEFAULT 'Draft',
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
    object_type      VARCHAR(60)  NOT NULL,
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
    status           VARCHAR(20)  NOT NULL DEFAULT 'Uploaded',
    source_format    VARCHAR(20)  NOT NULL DEFAULT 'JSON',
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
    status           VARCHAR(20)  NOT NULL DEFAULT 'Pending',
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
    severity         VARCHAR(10)  NOT NULL DEFAULT 'Error',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    CONSTRAINT pk_staging_error PRIMARY KEY (id),
    CONSTRAINT fk_staging_error_batch FOREIGN KEY (organization_id, batch_id)
        REFERENCES mig.staging_batch (organization_id, id),
    CONSTRAINT fk_staging_error_row FOREIGN KEY (organization_id, row_id)
        REFERENCES mig.staging_row (organization_id, id)
);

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

CREATE TABLE mig.processed_event (
    event_id      UUID         NOT NULL,
    event_type    VARCHAR(150) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT pk_mig_processed_event PRIMARY KEY (event_id)
);
