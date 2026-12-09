-- inventory_db — Gelombang 4 Fase 4A: EWM (Storage Bins, Batch/Lot) & QM (Inspection Plans & Lots)

CREATE TABLE IF NOT EXISTS inv.storage_bin (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    warehouse_id    uuid          NOT NULL REFERENCES inv.warehouse (id) ON DELETE CASCADE,
    code            varchar(50)   NOT NULL,
    zone            varchar(30)   NOT NULL DEFAULT 'Bulk' CHECK (zone IN ('Receiving', 'Bulk', 'Pick', 'Quarantine', 'Shipping')),
    aisle           varchar(20),
    rack            varchar(20),
    bin_level       varchar(20),
    max_capacity    numeric(20,4) NOT NULL DEFAULT 0 CHECK (max_capacity >= 0),
    is_active       boolean       NOT NULL DEFAULT true,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_storage_bin_code UNIQUE (warehouse_id, code)
);

CREATE TABLE IF NOT EXISTS inv.stock_batch (
    id               uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid          NOT NULL,
    warehouse_id     uuid          NOT NULL REFERENCES inv.warehouse (id),
    storage_bin_id   uuid          REFERENCES inv.storage_bin (id),
    item_id          uuid          NOT NULL,
    batch_no         varchar(60)   NOT NULL,
    serial_no        varchar(60),
    manufacture_date date,
    expiry_date      date,
    on_hand_qty      numeric(20,4) NOT NULL DEFAULT 0 CHECK (on_hand_qty >= 0),
    quarantine_qty   numeric(20,4) NOT NULL DEFAULT 0 CHECK (quarantine_qty >= 0),
    status           varchar(25)   NOT NULL DEFAULT 'Unrestricted' CHECK (status IN ('Unrestricted', 'QualityInspection', 'Blocked', 'Expired')),
    created_at       timestamptz   NOT NULL DEFAULT now(),
    created_by       uuid          NOT NULL,
    updated_at       timestamptz   NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_stock_batch_no UNIQUE (organization_id, warehouse_id, item_id, batch_no)
);

CREATE TABLE IF NOT EXISTS inv.inspection_plan (
    id               uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  uuid         NOT NULL,
    code             varchar(50)  NOT NULL,
    item_id          uuid         NOT NULL,
    inspection_stage varchar(20)  NOT NULL CHECK (inspection_stage IN ('Inbound', 'InProcess', 'Outbound')),
    check_criteria   text         NOT NULL,
    sample_size_pct  numeric(5,2) NOT NULL DEFAULT 100 CHECK (sample_size_pct > 0 AND sample_size_pct <= 100),
    is_active        boolean      NOT NULL DEFAULT true,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    created_by       uuid         NOT NULL,
    updated_at       timestamptz  NOT NULL DEFAULT now(),
    updated_by       uuid,
    deleted_at       timestamptz,
    row_version      integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_inspection_plan_code UNIQUE (organization_id, code)
);

CREATE TABLE IF NOT EXISTS inv.inspection_lot (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    lot_no              varchar(50)   NOT NULL,
    inspection_plan_id  uuid          REFERENCES inv.inspection_plan (id),
    warehouse_id        uuid          NOT NULL REFERENCES inv.warehouse (id),
    item_id             uuid          NOT NULL,
    batch_id            uuid          REFERENCES inv.stock_batch (id),
    source_document_ref varchar(100),
    inspected_qty       numeric(20,4) NOT NULL DEFAULT 0 CHECK (inspected_qty > 0),
    passed_qty          numeric(20,4) NOT NULL DEFAULT 0 CHECK (passed_qty >= 0),
    rejected_qty        numeric(20,4) NOT NULL DEFAULT 0 CHECK (rejected_qty >= 0),
    status              varchar(20)   NOT NULL DEFAULT 'Open' CHECK (status IN ('Open', 'InInspection', 'Accepted', 'Rejected', 'Partial')),
    usage_decision      varchar(30)   NOT NULL DEFAULT 'Pending' CHECK (usage_decision IN ('Pending', 'ReleaseUnrestricted', 'ReturnToVendor', 'Scrap')),
    capa_notes          text,
    decided_by          uuid,
    decided_at          timestamptz,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_inspection_lot_no UNIQUE (organization_id, lot_no)
);

CREATE INDEX IF NOT EXISTS idx_inv_storage_bin_wh ON inv.storage_bin (warehouse_id, zone) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_inv_stock_batch_fefo ON inv.stock_batch (organization_id, item_id, status, expiry_date ASC NULLS LAST) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_inv_inspection_lot_org_status ON inv.inspection_lot (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE inv.storage_bin ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.storage_bin;
CREATE POLICY scope_isolation ON inv.storage_bin
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.stock_batch ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.stock_batch;
CREATE POLICY scope_isolation ON inv.stock_batch
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.inspection_plan ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.inspection_plan;
CREATE POLICY scope_isolation ON inv.inspection_plan
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.inspection_lot ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.inspection_lot;
CREATE POLICY scope_isolation ON inv.inspection_lot
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON inv.storage_bin;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.storage_bin FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON inv.stock_batch;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.stock_batch FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON inv.inspection_plan;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.inspection_plan FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON inv.inspection_lot;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.inspection_lot FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
