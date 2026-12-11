CREATE SCHEMA IF NOT EXISTS ntf;

CREATE TABLE ntf.notification_template (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    code             varchar(80)  NOT NULL,
    channel          varchar(20)  NOT NULL,
    subject_template varchar(250) NOT NULL,
    body_template    text         NOT NULL,
    is_active        boolean      NOT NULL DEFAULT TRUE,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ntf.notification_message (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    template_code    varchar(80),
    channel          varchar(20)  NOT NULL,
    recipient        varchar(255) NOT NULL,
    subject          varchar(250) NOT NULL,
    body             text         NOT NULL,
    status           varchar(30)  NOT NULL DEFAULT 'Queued',
    attempt_count    integer      NOT NULL DEFAULT 0,
    last_error       text,
    sent_at          timestamptz,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ntf.webhook_endpoint (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    name             varchar(120) NOT NULL,
    target_url       varchar(500) NOT NULL,
    event_types      text[]       NOT NULL DEFAULT '{}',
    signing_secret   varchar(255) NOT NULL,
    is_active        boolean      NOT NULL DEFAULT TRUE,
    timeout_ms       integer      NOT NULL DEFAULT 5000,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ntf.webhook_delivery (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    endpoint_id      uuid         NOT NULL REFERENCES ntf.webhook_endpoint(id) ON DELETE CASCADE,
    event_id         uuid         NOT NULL,
    event_type       varchar(150) NOT NULL,
    payload          jsonb        NOT NULL,
    signature_hmac   varchar(100) NOT NULL,
    status           varchar(30)  NOT NULL DEFAULT 'Pending',
    attempt_count    integer      NOT NULL DEFAULT 0,
    max_attempts     integer      NOT NULL DEFAULT 5,
    next_retry_at    timestamptz,
    http_status      integer,
    last_error       text,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ntf.inbound_webhook_log (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    provider         varchar(80)  NOT NULL,
    event_key        varchar(150) NOT NULL,
    signature_valid  boolean      NOT NULL DEFAULT FALSE,
    payload          jsonb        NOT NULL,
    received_at      timestamptz  NOT NULL DEFAULT now(),
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ntf.outbox (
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

CREATE TABLE ntf.processed_event (
    event_id      uuid         NOT NULL,
    event_type    varchar(150) NOT NULL,
    processed_at  timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);
