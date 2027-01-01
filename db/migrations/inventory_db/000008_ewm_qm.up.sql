-- inventory_db — EWM, QM & PM
-- BLUEPRINT §8.2.1 butir 4: HU/SSCC, Wave Picking, Serial Number,
-- CoA, CAPA 8D, Dynamic Skip-Lot, Special Stocks.

ALTER TABLE inv.inspection_plan
    ADD COLUMN IF NOT EXISTS skip_lot_enabled   boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS skip_interval      integer NOT NULL DEFAULT 0 CHECK (skip_interval >= 0),
    ADD COLUMN IF NOT EXISTS consecutive_passed integer NOT NULL DEFAULT 0 CHECK (consecutive_passed >= 0);

CREATE TABLE IF NOT EXISTS inv.handling_unit (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    sscc            varchar(20)   NOT NULL,
    hu_type         varchar(20)   NOT NULL DEFAULT 'Carton'
                    CHECK (hu_type IN ('Pallet', 'Case', 'Carton', 'Pack')),
    parent_hu_id    uuid          REFERENCES inv.handling_unit (id) ON DELETE SET NULL,
    warehouse_id    uuid          NOT NULL,
    storage_bin_id  uuid,
    item_id         uuid,
    batch_id        uuid,
    quantity        numeric(20,4) NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    status          varchar(20)   NOT NULL DEFAULT 'Open'
                    CHECK (status IN ('Open', 'Packed', 'Stored', 'Shipped')),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_handling_unit_sscc UNIQUE (organization_id, sscc),
    CONSTRAINT chk_inv_handling_unit_not_self CHECK (parent_hu_id IS NULL OR parent_hu_id <> id)
);

CREATE INDEX IF NOT EXISTS idx_inv_hu_parent
    ON inv.handling_unit (parent_hu_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_inv_hu_warehouse
    ON inv.handling_unit (warehouse_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS inv.serial_number (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    item_id             uuid          NOT NULL,
    serial_no           varchar(80)   NOT NULL,
    warehouse_id        uuid,
    batch_id            uuid,
    status              varchar(20)   NOT NULL DEFAULT 'InStock'
                        CHECK (status IN ('InStock', 'Reserved', 'Issued', 'Returned', 'Scrapped')),
    source_document_ref varchar(100),
    created_at          timestamptz   NOT NULL DEFAULT now(),
    created_by          uuid          NOT NULL,
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    row_version         integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_serial_number UNIQUE (organization_id, item_id, serial_no)
);

CREATE INDEX IF NOT EXISTS idx_inv_serial_item
    ON inv.serial_number (item_id, status) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS inv.pick_wave (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    wave_no         varchar(50)   NOT NULL,
    warehouse_id    uuid          NOT NULL,
    assigned_to     uuid,
    status          varchar(20)   NOT NULL DEFAULT 'Planned'
                    CHECK (status IN ('Planned', 'Released', 'Picking', 'Picked', 'Cancelled')),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_pick_wave_no UNIQUE (organization_id, wave_no)
);

CREATE INDEX IF NOT EXISTS idx_inv_pick_wave_wh
    ON inv.pick_wave (warehouse_id, status) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS inv.pick_wave_line (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    pick_wave_id    uuid          NOT NULL REFERENCES inv.pick_wave (id) ON DELETE CASCADE,
    line_no         integer       NOT NULL,
    item_id         uuid          NOT NULL,
    storage_bin_id  uuid,
    batch_id        uuid,
    requested_qty   numeric(20,4) NOT NULL CHECK (requested_qty > 0),
    picked_qty      numeric(20,4) NOT NULL DEFAULT 0 CHECK (picked_qty >= 0),
    status          varchar(20)   NOT NULL DEFAULT 'Open' CHECK (status IN ('Open', 'Picked')),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_pick_wave_line UNIQUE (pick_wave_id, line_no),
    CONSTRAINT chk_inv_pick_wave_line_qty CHECK (picked_qty <= requested_qty)
);

CREATE TABLE IF NOT EXISTS inv.special_stock_balance (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    special_stock_type varchar(20)   NOT NULL
                       CHECK (special_stock_type IN ('Subcontract', 'Consignment', 'STO2Step', 'Project', 'SalesOrder')),
    vendor_id          uuid,
    customer_id        uuid,
    reference_no       varchar(100)  NOT NULL DEFAULT '',
    warehouse_id       uuid          NOT NULL,
    item_id            uuid          NOT NULL,
    quantity           numeric(20,4) NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    status             varchar(20)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Closed')),
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_inv_special_stock
    ON inv.special_stock_balance (organization_id, special_stock_type, item_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS inv.qm_certificate (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    certificate_no     varchar(50)   NOT NULL,
    certificate_type   varchar(20)   NOT NULL DEFAULT 'CoA' CHECK (certificate_type IN ('CoA', 'CoC')),
    inspection_lot_id  uuid,
    item_id            uuid          NOT NULL,
    batch_id           uuid,
    vendor_id          uuid,
    issued_date        date,
    valid_until        date,
    status             varchar(20)   NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft', 'Issued', 'Revoked')),
    notes              text,
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_qm_certificate_no UNIQUE (organization_id, certificate_no),
    CONSTRAINT chk_inv_qm_certificate_dates CHECK (valid_until IS NULL OR issued_date IS NULL OR valid_until >= issued_date)
);

CREATE TABLE IF NOT EXISTS inv.qm_capa_notification (
    id                  uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     uuid          NOT NULL,
    capa_no             varchar(50)   NOT NULL,
    source              varchar(20)   NOT NULL DEFAULT 'InspectionLot'
                        CHECK (source IN ('InspectionLot', 'Complaint', 'Audit')),
    source_ref          varchar(100)  NOT NULL DEFAULT '',
    item_id             uuid,
    severity            varchar(15)   NOT NULL DEFAULT 'Medium'
                        CHECK (severity IN ('Low', 'Medium', 'High', 'Critical')),
    status              varchar(20)   NOT NULL DEFAULT 'Open' CHECK (status IN ('Open', 'InProgress', 'Closed')),
    d_step              integer       NOT NULL DEFAULT 1 CHECK (d_step BETWEEN 1 AND 8),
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
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_capa_no UNIQUE (organization_id, capa_no)
);

CREATE INDEX IF NOT EXISTS idx_inv_capa_status
    ON inv.qm_capa_notification (organization_id, status, severity) WHERE deleted_at IS NULL;

ALTER TABLE inv.handling_unit ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.handling_unit;
CREATE POLICY scope_isolation ON inv.handling_unit
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.serial_number ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.serial_number;
CREATE POLICY scope_isolation ON inv.serial_number
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.pick_wave ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.pick_wave;
CREATE POLICY scope_isolation ON inv.pick_wave
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.pick_wave_line ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.pick_wave_line;
CREATE POLICY scope_isolation ON inv.pick_wave_line
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.special_stock_balance ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.special_stock_balance;
CREATE POLICY scope_isolation ON inv.special_stock_balance
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.qm_certificate ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.qm_certificate;
CREATE POLICY scope_isolation ON inv.qm_certificate
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.qm_capa_notification ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.qm_capa_notification;
CREATE POLICY scope_isolation ON inv.qm_capa_notification
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON inv.handling_unit;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.handling_unit FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON inv.serial_number;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.serial_number FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON inv.pick_wave;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.pick_wave FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON inv.pick_wave_line;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.pick_wave_line FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON inv.special_stock_balance;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.special_stock_balance FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON inv.qm_certificate;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.qm_certificate FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON inv.qm_capa_notification;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.qm_capa_notification FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
