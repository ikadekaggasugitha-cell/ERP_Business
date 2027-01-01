-- sqlc catalog for manufacturing-service (plain DDL for type inference ONLY).
-- Authoritative schema (RLS via app.org_scope, tg_touch_row trigger, RANGE-
-- partitioned outbox) lives in db/migrations/manufacturing_db.
-- Principal aggregate = mfg.work_order; BOM aggregate = mfg.bill_of_material
-- (+ mfg.bom_line) provides the child/line pattern.
-- Keep this catalog in sync (sqlc diff gate in CI).
CREATE SCHEMA IF NOT EXISTS mfg;

CREATE TABLE mfg.bill_of_material (
    id              uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid         NOT NULL,
    code            varchar(50)  NOT NULL,
    product_item_id uuid         NOT NULL,
    version         integer      NOT NULL DEFAULT 1,
    is_active       boolean      NOT NULL DEFAULT TRUE,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    created_by      uuid         NOT NULL,
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.bom_line (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    bom_id            uuid          NOT NULL,
    line_no           integer       NOT NULL,
    component_item_id uuid          NOT NULL,
    quantity          numeric(20,4) NOT NULL DEFAULT 0,
    uom               varchar(20)   NOT NULL,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.work_order (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    wo_no           varchar(50)   NOT NULL,
    product_item_id uuid          NOT NULL,
    bom_id          uuid          NOT NULL,
    planned_qty     numeric(20,4) NOT NULL DEFAULT 0,
    produced_qty    numeric(20,4) NOT NULL DEFAULT 0,
    status          varchar(20)   NOT NULL DEFAULT 'Planned',
    sales_order_ref varchar(100),
    order_type          varchar(20)   NOT NULL DEFAULT 'MTS',
    sales_order_id      uuid,
    sales_order_line_id uuid,
    pegged_customer_id  uuid,
    backflush           boolean       NOT NULL DEFAULT false,
    scheduled_start     timestamptz,
    scheduled_end       timestamptz,
    correlation_id  uuid          NOT NULL,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.outbox (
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

CREATE TABLE mfg.processed_event (
    event_id     uuid         NOT NULL,
    event_type   varchar(150) NOT NULL,
    processed_at timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);

CREATE TABLE mfg.work_center (
    id                     uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id        uuid          NOT NULL,
    code                   varchar(50)   NOT NULL,
    name                   varchar(150)  NOT NULL,
    capacity_hours_per_day numeric(10,2) NOT NULL DEFAULT 8,
    hourly_rate            numeric(20,4) NOT NULL DEFAULT 0,
    is_active              boolean       NOT NULL DEFAULT true,
    created_at             timestamptz   NOT NULL DEFAULT now(),
    created_by             uuid          NOT NULL,
    updated_at             timestamptz   NOT NULL DEFAULT now(),
    updated_by             uuid,
    deleted_at             timestamptz,
    row_version            integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.routing_step (
    id                   uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id      uuid          NOT NULL,
    bom_id               uuid          NOT NULL,
    step_no              integer       NOT NULL,
    work_center_id       uuid          NOT NULL,
    operation_name       varchar(150)  NOT NULL,
    setup_minutes        numeric(10,2) NOT NULL DEFAULT 0,
    run_minutes_per_unit numeric(10,2) NOT NULL DEFAULT 0,
    is_external          boolean       NOT NULL DEFAULT false,
    external_vendor_id   uuid,
    external_price       numeric(20,4) NOT NULL DEFAULT 0,
    external_lead_days   integer       NOT NULL DEFAULT 0,
    created_at           timestamptz   NOT NULL DEFAULT now(),
    created_by           uuid          NOT NULL,
    updated_at           timestamptz   NOT NULL DEFAULT now(),
    updated_by           uuid,
    deleted_at           timestamptz,
    row_version          integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.bom_co_product (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    bom_id          uuid          NOT NULL,
    item_id         uuid          NOT NULL,
    co_product_type varchar(20)   NOT NULL,
    quantity        numeric(20,4) NOT NULL DEFAULT 0,
    uom             varchar(20)   NOT NULL DEFAULT 'PCS',
    cost_share_pct  numeric(9,4)  NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.repetitive_order (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    rep_no          varchar(50)   NOT NULL,
    product_item_id uuid          NOT NULL,
    bom_id          uuid          NOT NULL,
    work_center_id  uuid          NOT NULL,
    planned_qty     numeric(20,4) NOT NULL DEFAULT 0,
    produced_qty    numeric(20,4) NOT NULL DEFAULT 0,
    backflush       boolean       NOT NULL DEFAULT true,
    start_date      date          NOT NULL,
    end_date        date,
    status          varchar(20)   NOT NULL DEFAULT 'Planned',
    correlation_id  uuid          NOT NULL,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE mfg.capacity_schedule (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    work_center_id  uuid          NOT NULL,
    work_order_id   uuid,
    operation_name  varchar(150)  NOT NULL,
    step_no         integer       NOT NULL DEFAULT 1,
    start_time      timestamptz   NOT NULL,
    end_time        timestamptz   NOT NULL,
    required_hours  numeric(12,4) NOT NULL DEFAULT 0,
    sequence        integer       NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
