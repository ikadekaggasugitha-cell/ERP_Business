-- sales_db — Gelombang 4 Fase 4B: Transportation Management (Freight Orders)

CREATE TABLE IF NOT EXISTS so.freight_order (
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
    freight_cost          numeric(20,4) NOT NULL DEFAULT 0 CHECK (freight_cost >= 0),
    currency_code         varchar(3)    NOT NULL DEFAULT 'IDR',
    status                varchar(20)   NOT NULL DEFAULT 'Planned' CHECK (status IN ('Planned', 'Dispatched', 'InTransit', 'Delivered', 'Cancelled')),
    created_at            timestamptz   NOT NULL DEFAULT now(),
    created_by            uuid          NOT NULL,
    updated_at            timestamptz   NOT NULL DEFAULT now(),
    updated_by            uuid,
    deleted_at            timestamptz,
    row_version           integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_so_freight_order_no UNIQUE (organization_id, freight_no)
);

CREATE TABLE IF NOT EXISTS so.freight_order_delivery (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    freight_order_id uuid          NOT NULL REFERENCES so.freight_order (id) ON DELETE CASCADE,
    delivery_id      uuid          NOT NULL REFERENCES so.delivery (id),
    weight_kg        numeric(12,3) NOT NULL DEFAULT 0 CHECK (weight_kg >= 0),
    package_count    integer       NOT NULL DEFAULT 1 CHECK (package_count > 0),
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_so_freight_delivery UNIQUE (freight_order_id, delivery_id)
);

CREATE INDEX IF NOT EXISTS idx_so_freight_org_status ON so.freight_order (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE so.freight_order ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON so.freight_order;
CREATE POLICY scope_isolation ON so.freight_order
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE so.freight_order_delivery ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON so.freight_order_delivery;
CREATE POLICY scope_isolation ON so.freight_order_delivery
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON so.freight_order;
CREATE TRIGGER touch_row BEFORE UPDATE ON so.freight_order FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON so.freight_order_delivery;
CREATE TRIGGER touch_row BEFORE UPDATE ON so.freight_order_delivery FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
