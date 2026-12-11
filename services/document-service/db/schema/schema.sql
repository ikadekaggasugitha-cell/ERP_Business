CREATE SCHEMA IF NOT EXISTS dms;

CREATE TABLE dms.document_object (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    document_no      varchar(60)  NOT NULL,
    title            varchar(200) NOT NULL,
    category         varchar(60)  NOT NULL DEFAULT 'General',
    mime_type        varchar(120) NOT NULL DEFAULT 'application/octet-stream',
    size_bytes       bigint       NOT NULL DEFAULT 0,
    checksum_sha256  varchar(64),
    storage_bucket   varchar(100) NOT NULL DEFAULT 'erp-documents',
    storage_key      varchar(400) NOT NULL,
    current_version  integer      NOT NULL DEFAULT 1,
    status           varchar(30)  NOT NULL DEFAULT 'Active',
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE dms.document_version (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    document_id      uuid         NOT NULL REFERENCES dms.document_object(id) ON DELETE CASCADE,
    version_no       integer      NOT NULL,
    storage_key      varchar(400) NOT NULL,
    mime_type        varchar(120) NOT NULL DEFAULT 'application/octet-stream',
    size_bytes       bigint       NOT NULL DEFAULT 0,
    checksum_sha256  varchar(64),
    change_note      text,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE dms.entity_attachment_link (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    document_id      uuid         NOT NULL REFERENCES dms.document_object(id) ON DELETE CASCADE,
    entity_type      varchar(80)  NOT NULL,
    entity_id        uuid         NOT NULL,
    label            varchar(150),
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE dms.retention_policy (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    category         varchar(60)  NOT NULL,
    retain_days      integer      NOT NULL DEFAULT 2555,
    legal_hold       boolean      NOT NULL DEFAULT FALSE,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE dms.outbox (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type   varchar(100) NOT NULL,
    aggregate_id     uuid         NOT NULL,
    event_type       varchar(150) NOT NULL,
    payload          jsonb        NOT NULL,
    organization_id  uuid         NOT NULL,
    correlation_id   uuid         NOT NULL,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    published_at     timestamptz,
    PRIMARY KEY (id)
);

CREATE TABLE dms.processed_event (
    event_id      uuid         NOT NULL,
    event_type    varchar(150) NOT NULL,
    processed_at  timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);
