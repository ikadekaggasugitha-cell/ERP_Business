-- sqlc catalog for sales-service (plain DDL for type inference ONLY).
-- Authoritative schema (RLS via app.org_scope, tg_touch_row trigger, RANGE-
-- partitioned outbox) lives in db/migrations/sales_db.
-- Keep this catalog in sync (sqlc diff gate in CI).
CREATE SCHEMA IF NOT EXISTS so;

CREATE TABLE so.sales_order (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    so_no           varchar(50)   NOT NULL,
    customer_id     uuid          NOT NULL,
    order_date      date          NOT NULL,
    currency_code   varchar(3)    NOT NULL,
    total_amount    numeric(20,4) NOT NULL DEFAULT 0,
    status              varchar(20)   NOT NULL DEFAULT 'Draft',
    credit_check_status varchar(20)   NOT NULL DEFAULT 'Passed',
    order_type          varchar(20)   NOT NULL DEFAULT 'Standard',
    ship_to_customer_id uuid,
    vendor_id           uuid,
    quotation_id        uuid,
    correlation_id  uuid          NOT NULL,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.so_line (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    sales_order_id  uuid          NOT NULL,
    line_no         integer       NOT NULL,
    item_id         uuid          NOT NULL,
    order_qty       numeric(20,4) NOT NULL DEFAULT 0,
    unit_price      numeric(20,4) NOT NULL DEFAULT 0,
    discount_amount numeric(20,4) NOT NULL DEFAULT 0,
    tax_amount      numeric(20,4) NOT NULL DEFAULT 0,
    net_amount      numeric(20,4) NOT NULL DEFAULT 0,
    delivered_qty   numeric(20,4) NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.delivery (
    id              uuid        NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid        NOT NULL,
    delivery_no     varchar(50) NOT NULL,
    sales_order_id  uuid        NOT NULL,
    warehouse_id    uuid        NOT NULL,
    delivery_date   date        NOT NULL,
    status          varchar(20) NOT NULL DEFAULT 'Draft',
    correlation_id  uuid        NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      uuid        NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer     NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.delivery_line (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    delivery_id     uuid          NOT NULL,
    so_line_id      uuid          NOT NULL,
    line_no         integer       NOT NULL,
    item_id         uuid          NOT NULL,
    delivered_qty   numeric(20,4) NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.sales_quotation (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    quotation_no    varchar(50)   NOT NULL,
    customer_id     uuid          NOT NULL,
    quotation_date  date          NOT NULL,
    valid_until     date,
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    total_amount    numeric(20,4) NOT NULL DEFAULT 0,
    status          varchar(20)   NOT NULL DEFAULT 'Open',
    sales_order_id  uuid,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.sales_quotation_line (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    quotation_id    uuid          NOT NULL,
    line_no         integer       NOT NULL,
    item_id         uuid          NOT NULL,
    order_qty       numeric(20,4) NOT NULL DEFAULT 0,
    unit_price      numeric(20,4) NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.outbox (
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

CREATE TABLE so.processed_event (
    event_id     uuid         NOT NULL,
    event_type   varchar(150) NOT NULL,
    processed_at timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id)
);

CREATE TABLE so.masterdata_cache (
    organization_id   uuid          NOT NULL,
    party_id          uuid          NOT NULL,
    code              varchar(50)   NOT NULL DEFAULT '',
    name              varchar(200)  NOT NULL DEFAULT '',
    party_type        varchar(20)   NOT NULL DEFAULT '',
    credit_limit      numeric(20,4) NOT NULL DEFAULT 0,
    is_credit_blocked boolean       NOT NULL DEFAULT false,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, party_id)
);

CREATE TABLE so.pricing_condition (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    code            varchar(50)   NOT NULL,
    name            varchar(150)  NOT NULL,
    condition_type  varchar(20)   NOT NULL,
    customer_id     uuid,
    item_id         uuid,
    min_qty         numeric(20,4) NOT NULL DEFAULT 0,
    value           numeric(20,4) NOT NULL DEFAULT 0,
    priority        integer       NOT NULL DEFAULT 10,
    valid_from      date,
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

CREATE TABLE so.freight_order (
    id                    uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id       uuid          NOT NULL,
    freight_no            varchar(50)   NOT NULL,
    carrier_name          varchar(150)  NOT NULL,
    vehicle_no            varchar(50),
    driver_name           varchar(120),
    origin_warehouse_id   uuid,
    destination_address   text          NOT NULL,
    dispatch_date         date          NOT NULL,
    expected_arrival_date date,
    actual_arrival_date   date,
    freight_cost          numeric(20,4) NOT NULL DEFAULT 0,
    currency_code         varchar(3)    NOT NULL DEFAULT 'IDR',
    status                varchar(20)   NOT NULL DEFAULT 'Planned',
    created_at            timestamptz   NOT NULL DEFAULT now(),
    created_by            uuid          NOT NULL,
    updated_at            timestamptz   NOT NULL DEFAULT now(),
    updated_by            uuid,
    deleted_at            timestamptz,
    row_version           integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.freight_order_delivery (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    freight_order_id uuid          NOT NULL,
    delivery_id      uuid          NOT NULL,
    weight_kg        numeric(12,3) NOT NULL DEFAULT 0,
    package_count    integer       NOT NULL DEFAULT 1,
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.sales_return (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    rma_no          varchar(50)   NOT NULL,
    sales_order_id  uuid,
    customer_id     uuid          NOT NULL,
    return_type     varchar(20)   NOT NULL DEFAULT 'RMA',
    reason          text          NOT NULL DEFAULT '',
    tax_invoice_no  varchar(60),
    total_amount    numeric(20,4) NOT NULL DEFAULT 0,
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    status          varchar(20)   NOT NULL DEFAULT 'Draft',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.condition_contract (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    contract_no         varchar(50)   NOT NULL,
    name                varchar(150)  NOT NULL,
    customer_id         uuid          NOT NULL,
    condition_type      varchar(20)   NOT NULL,
    item_id             uuid,
    rate_pct            numeric(12,6) NOT NULL DEFAULT 0,
    valid_from          date          NOT NULL,
    valid_to            date,
    settlement_basis    varchar(20)   NOT NULL DEFAULT 'NetSales',
    settled_base_amount numeric(20,4) NOT NULL DEFAULT 0,
    settled_amount      numeric(20,4) NOT NULL DEFAULT 0,
    currency_code       varchar(3)    NOT NULL DEFAULT 'IDR',
    status              varchar(20)   NOT NULL DEFAULT 'Active',
    settled_at          timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE TABLE so.billing_plan (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    plan_no            varchar(50)   NOT NULL,
    sales_order_id     uuid          NOT NULL,
    customer_id        uuid          NOT NULL,
    total_amount       numeric(20,4) NOT NULL DEFAULT 0,
    installment_count  integer       NOT NULL DEFAULT 1,
    frequency          varchar(20)   NOT NULL DEFAULT 'Monthly',
    start_date         date          NOT NULL,
    end_date           date,
    currency_code      varchar(3)    NOT NULL DEFAULT 'IDR',
    status             varchar(20)   NOT NULL DEFAULT 'Active',
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
