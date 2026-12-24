CREATE SCHEMA IF NOT EXISTS out;

CREATE TABLE out.output_template (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    code             varchar(60)  NOT NULL,
    name             varchar(200) NOT NULL,
    document_type    varchar(40)  NOT NULL,
    output_format    varchar(20)  NOT NULL DEFAULT 'PDF',
    channel          varchar(20)  NOT NULL DEFAULT 'PRINT',
    title_template   varchar(250) NOT NULL,
    body_template    text         NOT NULL DEFAULT '',
    is_active        boolean      NOT NULL DEFAULT TRUE,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE out.determination_rule (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    document_type    varchar(40)  NOT NULL,
    condition_field  varchar(80)  NOT NULL DEFAULT '*',
    condition_value  varchar(200) NOT NULL DEFAULT '*',
    template_id      uuid         NOT NULL,
    channel          varchar(20)  NOT NULL DEFAULT 'PRINT',
    priority         integer      NOT NULL DEFAULT 100,
    is_active        boolean      NOT NULL DEFAULT TRUE,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE out.output_job (
    id                 uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid         NOT NULL,
    job_no             varchar(60)  NOT NULL,
    document_type      varchar(40)  NOT NULL,
    entity_id          uuid         NOT NULL,
    source_event_id    uuid,
    template_id        uuid,
    channel            varchar(20)  NOT NULL DEFAULT 'PRINT',
    recipient          varchar(200),
    status             varchar(20)  NOT NULL DEFAULT 'Pending',
    payload            jsonb        NOT NULL DEFAULT '{}'::jsonb,
    output_document_id uuid,
    file_name          varchar(200),
    storage_key        varchar(400),
    mime_type          varchar(120) NOT NULL DEFAULT 'application/pdf',
    size_bytes         bigint       NOT NULL DEFAULT 0,
    checksum_sha256    varchar(64),
    reprint_count      integer      NOT NULL DEFAULT 0,
    error_message      text,
    created_at         timestamptz  NOT NULL DEFAULT now(),
    created_by         uuid         NOT NULL,
    updated_at         timestamptz  NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE out.output_dispatch_log (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    job_id           uuid         NOT NULL,
    action           varchar(20)  NOT NULL DEFAULT 'Dispatch',
    channel          varchar(20)  NOT NULL,
    recipient        varchar(200),
    status           varchar(20)  NOT NULL DEFAULT 'Dispatched',
    error_message    text,
    attempted_at     timestamptz  NOT NULL DEFAULT now(),
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE out.outbox (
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

CREATE TABLE out.processed_event (
    event_id      uuid         NOT NULL,
    event_type    varchar(150) NOT NULL,
    processed_at  timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);
