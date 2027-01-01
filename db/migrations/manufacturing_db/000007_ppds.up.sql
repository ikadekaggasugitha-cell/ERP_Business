-- manufacturing_db 000007 — PP/DS: MTO, repetitive backflush, co-products,
-- external routing operations, finite capacity schedule.

ALTER TABLE mfg.work_order
    ADD COLUMN IF NOT EXISTS order_type          varchar(20) NOT NULL DEFAULT 'MTS',
    ADD COLUMN IF NOT EXISTS sales_order_id      uuid,
    ADD COLUMN IF NOT EXISTS sales_order_line_id uuid,
    ADD COLUMN IF NOT EXISTS pegged_customer_id  uuid,
    ADD COLUMN IF NOT EXISTS backflush           boolean     NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS scheduled_start     timestamptz,
    ADD COLUMN IF NOT EXISTS scheduled_end       timestamptz;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_mfg_work_order_type') THEN
        ALTER TABLE mfg.work_order ADD CONSTRAINT ck_mfg_work_order_type
            CHECK (order_type IN ('MTS', 'MTO'));
    END IF;
END $$;

ALTER TABLE mfg.routing_step
    ADD COLUMN IF NOT EXISTS is_external        boolean       NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS external_vendor_id uuid,
    ADD COLUMN IF NOT EXISTS external_price     numeric(20,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS external_lead_days integer       NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_mfg_routing_ext_price') THEN
        ALTER TABLE mfg.routing_step ADD CONSTRAINT ck_mfg_routing_ext_price
            CHECK (external_price >= 0 AND external_lead_days >= 0);
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS mfg.bom_co_product (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    bom_id          uuid          NOT NULL REFERENCES mfg.bill_of_material (id) ON DELETE CASCADE,
    item_id         uuid          NOT NULL,
    co_product_type varchar(20)   NOT NULL CHECK (co_product_type IN ('CoProduct', 'ByProduct')),
    quantity        numeric(20,4) NOT NULL CHECK (quantity > 0),
    uom             varchar(20)   NOT NULL DEFAULT 'PCS',
    cost_share_pct  numeric(9,4)  NOT NULL DEFAULT 0 CHECK (cost_share_pct >= 0 AND cost_share_pct <= 100),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_mfg_bom_co_product UNIQUE (bom_id, item_id, co_product_type)
);

CREATE INDEX IF NOT EXISTS idx_mfg_bom_co_product_bom
    ON mfg.bom_co_product (bom_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS mfg.repetitive_order (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    rep_no          varchar(50)   NOT NULL,
    product_item_id uuid          NOT NULL,
    bom_id          uuid          NOT NULL REFERENCES mfg.bill_of_material (id),
    work_center_id  uuid          NOT NULL REFERENCES mfg.work_center (id),
    planned_qty     numeric(20,4) NOT NULL CHECK (planned_qty > 0),
    produced_qty    numeric(20,4) NOT NULL DEFAULT 0 CHECK (produced_qty >= 0),
    backflush       boolean       NOT NULL DEFAULT true,
    start_date      date          NOT NULL,
    end_date        date,
    status          varchar(20)   NOT NULL DEFAULT 'Planned' CHECK (status IN ('Planned', 'Released', 'InProduction', 'Completed', 'Cancelled')),
    correlation_id  uuid          NOT NULL,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_mfg_repetitive_order_no UNIQUE (organization_id, rep_no)
);

CREATE INDEX IF NOT EXISTS idx_mfg_repetitive_order_status
    ON mfg.repetitive_order (organization_id, status) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS mfg.capacity_schedule (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    work_center_id  uuid          NOT NULL REFERENCES mfg.work_center (id),
    work_order_id   uuid,
    operation_name  varchar(150)  NOT NULL,
    step_no         integer       NOT NULL DEFAULT 1 CHECK (step_no > 0),
    start_time      timestamptz   NOT NULL,
    end_time        timestamptz   NOT NULL,
    required_hours  numeric(12,4) NOT NULL CHECK (required_hours > 0),
    sequence        integer       NOT NULL DEFAULT 0,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT ck_mfg_capacity_window CHECK (end_time > start_time)
);

CREATE INDEX IF NOT EXISTS idx_mfg_capacity_schedule_wc
    ON mfg.capacity_schedule (organization_id, work_center_id, start_time) WHERE deleted_at IS NULL;

ALTER TABLE mfg.bom_co_product ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mfg.bom_co_product;
CREATE POLICY scope_isolation ON mfg.bom_co_product
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE mfg.repetitive_order ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mfg.repetitive_order;
CREATE POLICY scope_isolation ON mfg.repetitive_order
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE mfg.capacity_schedule ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mfg.capacity_schedule;
CREATE POLICY scope_isolation ON mfg.capacity_schedule
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON mfg.bom_co_product;
CREATE TRIGGER touch_row BEFORE UPDATE ON mfg.bom_co_product FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON mfg.repetitive_order;
CREATE TRIGGER touch_row BEFORE UPDATE ON mfg.repetitive_order FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON mfg.capacity_schedule;
CREATE TRIGGER touch_row BEFORE UPDATE ON mfg.capacity_schedule FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
