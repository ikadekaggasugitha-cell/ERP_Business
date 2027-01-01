-- sqlc catalog for ar-service (plain DDL for type inference ONLY).
-- Authoritative schema (RANGE partitioning by invoice_date, RLS via app.org_scope,
-- tg_touch_row trigger, invoice_no registry trigger ar.tg_register_invoice_no,
-- partitioned outbox) lives in db/migrations/ar_db. Keep this catalog in sync
-- (sqlc diff gate in CI). Twin of ap-service; statuses differ (default 'Issued').
CREATE SCHEMA IF NOT EXISTS ar;

CREATE TABLE ar.ar_invoice (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    invoice_no         varchar(50)   NOT NULL,
    customer_id        uuid          NOT NULL,
    invoice_date       date          NOT NULL,
    due_date           date          NOT NULL,
    currency_code      varchar(3)    NOT NULL,
    exchange_rate      numeric(20,8) NOT NULL DEFAULT 1,
    total_amount       numeric(20,4) NOT NULL DEFAULT 0,
    outstanding_amount numeric(20,4) NOT NULL DEFAULT 0,
    status             varchar(20)   NOT NULL DEFAULT 'Issued',
    sales_order_ref    varchar(100),
    delivery_ref       varchar(100),
    gl_journal_ref     varchar(50),
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id, invoice_date)
);

CREATE TABLE ar.ar_invoice_line (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    ar_invoice_id    uuid          NOT NULL,
    invoice_date     date          NOT NULL,
    line_no          integer       NOT NULL,
    account_id       uuid          NOT NULL,
    item_id          uuid,
    quantity         numeric(20,4),
    unit_price       numeric(20,4),
    amount           numeric(20,4) NOT NULL DEFAULT 0,
    description      text,
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ar.ar_receipt_allocation (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    ar_invoice_id    uuid          NOT NULL,
    invoice_date     date          NOT NULL,
    receipt_id       uuid          NOT NULL,
    allocated_amount numeric(20,4) NOT NULL DEFAULT 0,
    discount_amount  numeric(20,4) NOT NULL DEFAULT 0,
    allocated_at     timestamptz   NOT NULL DEFAULT now(),
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ar.outbox (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type   varchar(100) NOT NULL,
    aggregate_id     uuid         NOT NULL,
    event_type       varchar(150) NOT NULL,
    payload          jsonb        NOT NULL,
    organization_id  uuid         NOT NULL,
    correlation_id   uuid         NOT NULL,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    published_at     timestamptz,
    PRIMARY KEY (id, created_at)
);

CREATE TABLE ar.processed_event (
    event_id     uuid         NOT NULL,
    event_type   varchar(150) NOT NULL,
    processed_at timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);

CREATE TABLE ar.masterdata_cache (
    organization_id uuid         NOT NULL,
    party_id        uuid         NOT NULL,
    code            varchar(50)  NOT NULL DEFAULT '',
    name            varchar(200) NOT NULL DEFAULT '',
    party_type      varchar(20)  NOT NULL DEFAULT '',
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, party_id)
);

CREATE TABLE ar.document_number_registry (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    document_type    varchar(50)  NOT NULL,
    document_number  varchar(50)  NOT NULL,
    fiscal_year      integer      NOT NULL,
    status           varchar(20)  NOT NULL DEFAULT 'Issued',
    source_ref       varchar(100),
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_document_number_registry UNIQUE (organization_id, document_type, fiscal_year, document_number)
);

CREATE TABLE ar.dunning_run (
    id                   uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id      uuid          NOT NULL,
    run_no               varchar(50)   NOT NULL,
    run_date             date          NOT NULL,
    status               varchar(20)   NOT NULL DEFAULT 'Draft',
    total_notices        integer       NOT NULL DEFAULT 0,
    total_overdue_amount numeric(20,4) NOT NULL DEFAULT 0,
    created_at           timestamptz   NOT NULL DEFAULT now(),
    created_by           uuid          NOT NULL,
    updated_at           timestamptz   NOT NULL DEFAULT now(),
    updated_by           uuid,
    deleted_at           timestamptz,
    row_version          integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ar.dunning_notice (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    dunning_run_id  uuid          NOT NULL REFERENCES ar.dunning_run (id) ON DELETE CASCADE,
    customer_id     uuid          NOT NULL,
    ar_invoice_id   uuid          NOT NULL,
    invoice_no      varchar(50)   NOT NULL,
    due_date        date          NOT NULL,
    days_overdue    integer       NOT NULL,
    dunning_level   integer       NOT NULL,
    overdue_amount  numeric(20,4) NOT NULL DEFAULT 0,
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    status          varchar(20)   NOT NULL DEFAULT 'Open',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ar.credit_account (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    customer_id         uuid          NOT NULL,
    credit_control_area varchar(20)   NOT NULL DEFAULT 'DEFAULT',
    credit_limit        numeric(20,4) NOT NULL DEFAULT 0,
    currency_code       varchar(3)    NOT NULL DEFAULT 'IDR',
    risk_category       varchar(15)   NOT NULL DEFAULT 'Low',
    status              varchar(20)   NOT NULL DEFAULT 'Active',
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE ar.credit_blocked_document (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    credit_control_area varchar(20)   NOT NULL DEFAULT 'DEFAULT',
    customer_id         uuid          NOT NULL,
    source_service      varchar(30)   NOT NULL DEFAULT 'sales-service',
    document_type       varchar(30)   NOT NULL,
    document_id         uuid          NOT NULL,
    document_no         varchar(80)   NOT NULL,
    exposure_amount     numeric(20,4) NOT NULL DEFAULT 0,
    currency_code       varchar(3)    NOT NULL DEFAULT 'IDR',
    block_reason        text          NOT NULL DEFAULT '',
    status              varchar(20)   NOT NULL DEFAULT 'Blocked',
    released_by         uuid,
    released_at         timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
