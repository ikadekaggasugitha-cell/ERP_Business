-- sqlc catalog for procurement-service (plain DDL for type inference ONLY).
-- Authoritative schema (RLS via app.org_scope, tg_touch_row trigger, RANGE-
-- partitioned outbox, doc-number uniqueness) lives in db/migrations/procurement_db.
-- Schemas: pr (requisition + outbox/cache), po (purchase order), gr (goods receipt).
-- Keep this catalog in sync (sqlc diff gate in CI).
CREATE SCHEMA IF NOT EXISTS pr;
CREATE SCHEMA IF NOT EXISTS po;
CREATE SCHEMA IF NOT EXISTS gr;

CREATE TABLE pr.purchase_requisition (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    pr_no           varchar(50)   NOT NULL,
    requester_id    uuid          NOT NULL,
    status          varchar(20)   NOT NULL DEFAULT 'Draft',
    workflow_ref    varchar(100),
    needed_date     date,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE pr.pr_line (
    id                      uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id         uuid          NOT NULL,
    purchase_requisition_id uuid          NOT NULL,
    line_no                 integer       NOT NULL,
    item_id                 uuid          NOT NULL,
    request_qty             numeric(20,4) NOT NULL DEFAULT 0,
    needed_date             date,
    created_at              timestamptz   NOT NULL DEFAULT now(),
    created_by              uuid          NOT NULL,
    updated_at              timestamptz   NOT NULL DEFAULT now(),
    updated_by              uuid,
    deleted_at              timestamptz,
    row_version             integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE po.purchase_order (
    id                      uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id         uuid          NOT NULL,
    po_no                   varchar(50)   NOT NULL,
    vendor_id               uuid          NOT NULL,
    purchase_requisition_id uuid,
    order_date              date          NOT NULL,
    currency_code           varchar(3)    NOT NULL,
    exchange_rate           numeric(20,8) NOT NULL DEFAULT 1,
    total_amount            numeric(20,4) NOT NULL DEFAULT 0,
    status                  varchar(20)   NOT NULL DEFAULT 'Draft',
    created_at              timestamptz   NOT NULL DEFAULT now(),
    created_by              uuid          NOT NULL,
    updated_at              timestamptz   NOT NULL DEFAULT now(),
    updated_by              uuid,
    deleted_at              timestamptz,
    row_version             integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE po.po_line (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    purchase_order_id uuid          NOT NULL,
    line_no           integer       NOT NULL,
    item_id           uuid          NOT NULL,
    order_qty         numeric(20,4) NOT NULL DEFAULT 0,
    received_qty      numeric(20,4) NOT NULL DEFAULT 0,
    unit_price        numeric(20,4) NOT NULL DEFAULT 0,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE gr.goods_receipt (
    id                uuid        NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid        NOT NULL,
    gr_no             varchar(50) NOT NULL,
    purchase_order_id uuid        NOT NULL,
    warehouse_id      uuid        NOT NULL,
    receipt_date      date        NOT NULL,
    status            varchar(20) NOT NULL DEFAULT 'Draft',
    correlation_id    uuid        NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    created_by        uuid        NOT NULL,
    updated_at        timestamptz NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer     NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE gr.gr_line (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    goods_receipt_id uuid          NOT NULL,
    po_line_id       uuid          NOT NULL,
    line_no          integer       NOT NULL,
    received_qty     numeric(20,4) NOT NULL DEFAULT 0,
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE pr.outbox (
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

CREATE TABLE pr.processed_event (
    event_id     uuid         NOT NULL,
    event_type   varchar(150) NOT NULL,
    processed_at timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);

CREATE TABLE pr.masterdata_cache (
    organization_id uuid         NOT NULL,
    party_id        uuid         NOT NULL,
    code            varchar(50)  NOT NULL DEFAULT '',
    name            varchar(200) NOT NULL DEFAULT '',
    party_type      varchar(20)  NOT NULL DEFAULT '',
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, party_id)
);

CREATE TABLE pr.rfq (
    id                      uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id         uuid         NOT NULL,
    rfq_no                  varchar(50)  NOT NULL,
    purchase_requisition_id uuid,
    title                   varchar(200) NOT NULL,
    deadline_date           date,
    status                  varchar(20)  NOT NULL DEFAULT 'Open',
    awarded_vendor_id       uuid,
    awarded_po_id           uuid,
    created_at              timestamptz  NOT NULL DEFAULT now(),
    created_by              uuid         NOT NULL,
    updated_at              timestamptz  NOT NULL DEFAULT now(),
    updated_by              uuid,
    deleted_at              timestamptz,
    row_version             integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE pr.rfq_quote (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    rfq_id            uuid          NOT NULL,
    vendor_id         uuid          NOT NULL,
    item_id           uuid          NOT NULL,
    quoted_qty        numeric(20,4) NOT NULL DEFAULT 0,
    quoted_unit_price numeric(20,4) NOT NULL DEFAULT 0,
    lead_time_days    integer       NOT NULL DEFAULT 0,
    notes             text,
    is_winner         boolean       NOT NULL DEFAULT false,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE pr.outline_agreement (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    agreement_no    varchar(50)   NOT NULL,
    vendor_id       uuid          NOT NULL,
    agreement_type  varchar(30)   NOT NULL DEFAULT 'Contract',
    valid_from      date          NOT NULL,
    valid_to        date          NOT NULL,
    target_value    numeric(20,4) NOT NULL DEFAULT 0,
    consumed_value  numeric(20,4) NOT NULL DEFAULT 0,
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    status          varchar(20)   NOT NULL DEFAULT 'Active',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE pr.supplier_evaluation (
    id              uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid         NOT NULL,
    vendor_id       uuid         NOT NULL,
    eval_period     varchar(20)  NOT NULL,
    otd_score       numeric(5,2) NOT NULL DEFAULT 0,
    quality_score   numeric(5,2) NOT NULL DEFAULT 0,
    price_score     numeric(5,2) NOT NULL DEFAULT 0,
    overall_score   numeric(5,2) NOT NULL DEFAULT 0,
    notes           text,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    created_by      uuid         NOT NULL,
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE pr.purchasing_info_record (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    info_record_no  varchar(50)   NOT NULL,
    vendor_id       uuid          NOT NULL,
    item_id         uuid          NOT NULL,
    unit_price      numeric(20,4) NOT NULL DEFAULT 0,
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    min_order_qty   numeric(20,4) NOT NULL DEFAULT 1,
    lead_time_days  integer       NOT NULL DEFAULT 0,
    valid_from      date          NOT NULL,
    valid_to        date,
    is_active       boolean       NOT NULL DEFAULT true,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE po.planned_delivery_cost (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    purchase_order_id uuid          NOT NULL REFERENCES po.purchase_order (id) ON DELETE CASCADE,
    cost_type         varchar(30)   NOT NULL DEFAULT 'Freight',
    description       varchar(200)  NOT NULL DEFAULT '',
    amount            numeric(20,4) NOT NULL DEFAULT 0,
    allocation_method varchar(20)   NOT NULL DEFAULT 'ByValue',
    currency_code     varchar(3)    NOT NULL DEFAULT 'IDR',
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE po.subcontract_component (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    purchase_order_id uuid          NOT NULL REFERENCES po.purchase_order (id) ON DELETE CASCADE,
    po_line_id        uuid          NOT NULL REFERENCES po.po_line (id) ON DELETE CASCADE,
    component_item_id uuid          NOT NULL,
    required_qty      numeric(20,4) NOT NULL DEFAULT 0,
    issued_qty        numeric(20,4) NOT NULL DEFAULT 0,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE po.ers_settlement (
    id                   uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id      uuid          NOT NULL,
    purchase_order_id    uuid          NOT NULL REFERENCES po.purchase_order (id) ON DELETE CASCADE,
    document_no          varchar(50)   NOT NULL,
    base_amount          numeric(20,4) NOT NULL DEFAULT 0,
    delivery_cost_amount numeric(20,4) NOT NULL DEFAULT 0,
    total_amount         numeric(20,4) NOT NULL DEFAULT 0,
    currency_code        varchar(3)    NOT NULL DEFAULT 'IDR',
    created_at           timestamptz   NOT NULL DEFAULT now(),
    created_by           uuid          NOT NULL,
    PRIMARY KEY (id)
);
