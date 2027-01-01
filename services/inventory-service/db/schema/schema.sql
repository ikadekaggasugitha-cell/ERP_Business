-- sqlc catalog for inventory-service (plain DDL for type inference ONLY).
-- Authoritative schema (RANGE-partitioned stock_movement by movement_date, RLS
-- via app.org_scope, tg_touch_row trigger, generated available_qty column,
-- RANGE-partitioned outbox) lives in db/migrations/inventory_db.
-- Keep this catalog in sync (sqlc diff gate in CI).
CREATE SCHEMA IF NOT EXISTS inv;

CREATE TABLE inv.warehouse (
    id                  uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid         NOT NULL,
    code                varchar(50)  NOT NULL,
    name                varchar(150) NOT NULL,
    organization_ref_id uuid         NOT NULL,
    created_at          timestamptz  NOT NULL DEFAULT now(),
    created_by          uuid         NOT NULL,
    updated_at          timestamptz  NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.stock_balance (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    warehouse_id    uuid          NOT NULL,
    item_id         uuid          NOT NULL,
    on_hand_qty     numeric(20,4) NOT NULL DEFAULT 0,
    reserved_qty    numeric(20,4) NOT NULL DEFAULT 0,
    available_qty   numeric(20,4) NOT NULL DEFAULT 0,
    avg_cost        numeric(20,4) NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_stock_balance UNIQUE (organization_id, warehouse_id, item_id)
);

CREATE TABLE inv.stock_movement (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    movement_date       date          NOT NULL,
    warehouse_id        uuid          NOT NULL,
    item_id             uuid          NOT NULL,
    movement_type       varchar(20)   NOT NULL,
    quantity            numeric(20,4) NOT NULL,
    source_document_ref varchar(100),
    correlation_id      uuid          NOT NULL,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id, movement_date)
);

CREATE TABLE inv.stock_reservation (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    item_id         uuid          NOT NULL,
    warehouse_id    uuid          NOT NULL,
    reserved_qty    numeric(20,4) NOT NULL DEFAULT 0,
    sales_order_ref varchar(100)  NOT NULL,
    status          varchar(20)   NOT NULL DEFAULT 'Reserved',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.outbox (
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

CREATE TABLE inv.processed_event (
    event_id     uuid         NOT NULL,
    event_type   varchar(150) NOT NULL,
    processed_at timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);

CREATE TABLE inv.masterdata_cache (
    organization_id uuid         NOT NULL,
    party_id        uuid         NOT NULL,
    code            varchar(50)  NOT NULL DEFAULT '',
    name            varchar(200) NOT NULL DEFAULT '',
    party_type      varchar(20)  NOT NULL DEFAULT '',
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, party_id)
);

CREATE TABLE inv.physical_count (
    id              uuid        NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid        NOT NULL,
    count_no        varchar(50) NOT NULL,
    warehouse_id    uuid        NOT NULL,
    count_date      date        NOT NULL,
    status          varchar(20) NOT NULL DEFAULT 'Draft',
    notes           text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      uuid        NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer     NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.physical_count_line (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    physical_count_id uuid          NOT NULL,
    item_id           uuid          NOT NULL,
    system_qty        numeric(20,4) NOT NULL DEFAULT 0,
    counted_qty       numeric(20,4) NOT NULL DEFAULT 0,
    variance_qty      numeric(20,4) NOT NULL DEFAULT 0,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.storage_bin (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    warehouse_id    uuid          NOT NULL,
    code            varchar(50)   NOT NULL,
    zone            varchar(30)   NOT NULL DEFAULT 'Bulk',
    aisle           varchar(20),
    rack            varchar(20),
    bin_level       varchar(20),
    max_capacity    numeric(20,4) NOT NULL DEFAULT 0,
    is_active       boolean       NOT NULL DEFAULT true,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.stock_batch (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    warehouse_id     uuid          NOT NULL,
    storage_bin_id   uuid,
    item_id          uuid          NOT NULL,
    batch_no         varchar(60)   NOT NULL,
    serial_no        varchar(60),
    manufacture_date date,
    expiry_date      date,
    on_hand_qty      numeric(20,4) NOT NULL DEFAULT 0,
    quarantine_qty   numeric(20,4) NOT NULL DEFAULT 0,
    status           varchar(25)   NOT NULL DEFAULT 'Unrestricted',
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.inspection_plan (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    code             varchar(50)  NOT NULL,
    item_id          uuid         NOT NULL,
    inspection_stage varchar(20)  NOT NULL,
    check_criteria   text         NOT NULL,
    sample_size_pct  numeric(5,2) NOT NULL DEFAULT 100,
    is_active        boolean      NOT NULL DEFAULT true,
    skip_lot_enabled   boolean    NOT NULL DEFAULT false,
    skip_interval      integer    NOT NULL DEFAULT 0,
    consecutive_passed integer    NOT NULL DEFAULT 0,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.inspection_lot (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    lot_no              varchar(50)   NOT NULL,
    inspection_plan_id  uuid,
    warehouse_id        uuid          NOT NULL,
    item_id             uuid          NOT NULL,
    batch_id            uuid,
    source_document_ref varchar(100),
    inspected_qty       numeric(20,4) NOT NULL DEFAULT 0,
    passed_qty          numeric(20,4) NOT NULL DEFAULT 0,
    rejected_qty        numeric(20,4) NOT NULL DEFAULT 0,
    status              varchar(20)   NOT NULL DEFAULT 'Open',
    usage_decision      varchar(30)   NOT NULL DEFAULT 'Pending',
    capa_notes          text,
    decided_by          uuid,
    decided_at          timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.handling_unit (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    sscc            varchar(20)   NOT NULL,
    hu_type         varchar(20)   NOT NULL DEFAULT 'Carton',
    parent_hu_id    uuid          REFERENCES inv.handling_unit (id) ON DELETE SET NULL,
    warehouse_id    uuid          NOT NULL,
    storage_bin_id  uuid,
    item_id         uuid,
    batch_id        uuid,
    quantity        numeric(20,4) NOT NULL DEFAULT 0,
    status          varchar(20)   NOT NULL DEFAULT 'Open',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.serial_number (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    item_id             uuid          NOT NULL,
    serial_no           varchar(80)   NOT NULL,
    warehouse_id        uuid,
    batch_id            uuid,
    status              varchar(20)   NOT NULL DEFAULT 'InStock',
    source_document_ref varchar(100),
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.pick_wave (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    wave_no         varchar(50)   NOT NULL,
    warehouse_id    uuid          NOT NULL,
    assigned_to     uuid,
    status          varchar(20)   NOT NULL DEFAULT 'Planned',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.pick_wave_line (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    pick_wave_id    uuid          NOT NULL REFERENCES inv.pick_wave (id) ON DELETE CASCADE,
    line_no         integer       NOT NULL,
    item_id         uuid          NOT NULL,
    storage_bin_id  uuid,
    batch_id        uuid,
    requested_qty   numeric(20,4) NOT NULL,
    picked_qty      numeric(20,4) NOT NULL DEFAULT 0,
    status          varchar(20)   NOT NULL DEFAULT 'Open',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.special_stock_balance (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    special_stock_type varchar(20)   NOT NULL,
    vendor_id          uuid,
    customer_id        uuid,
    reference_no       varchar(100)  NOT NULL DEFAULT '',
    warehouse_id       uuid          NOT NULL,
    item_id            uuid          NOT NULL,
    quantity           numeric(20,4) NOT NULL DEFAULT 0,
    status             varchar(20)   NOT NULL DEFAULT 'Active',
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.qm_certificate (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    certificate_no     varchar(50)   NOT NULL,
    certificate_type   varchar(20)   NOT NULL DEFAULT 'CoA',
    inspection_lot_id  uuid,
    item_id            uuid          NOT NULL,
    batch_id           uuid,
    vendor_id          uuid,
    issued_date        date,
    valid_until        date,
    status             varchar(20)   NOT NULL DEFAULT 'Draft',
    notes              text,
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE inv.qm_capa_notification (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    capa_no             varchar(50)   NOT NULL,
    source              varchar(20)   NOT NULL DEFAULT 'InspectionLot',
    source_ref          varchar(100)  NOT NULL DEFAULT '',
    item_id             uuid,
    severity            varchar(15)   NOT NULL DEFAULT 'Medium',
    status              varchar(20)   NOT NULL DEFAULT 'Open',
    d_step              integer       NOT NULL DEFAULT 1,
    problem_description text          NOT NULL,
    root_cause          text,
    corrective_action   text,
    preventive_action   text,
    owner_id            uuid,
    due_date            date,
    closed_at           timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
