-- procurement_db — MM & Landed Cost
-- BLUEPRINT §8.2.1 butir 1: PIR, Planned Delivery Cost, Subcontracting, ERS

CREATE TABLE IF NOT EXISTS pr.purchasing_info_record (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    info_record_no  varchar(50)   NOT NULL,
    vendor_id       uuid          NOT NULL,
    item_id         uuid          NOT NULL,
    unit_price      numeric(20,4) NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    min_order_qty   numeric(20,4) NOT NULL DEFAULT 1 CHECK (min_order_qty > 0),
    lead_time_days  integer       NOT NULL DEFAULT 0 CHECK (lead_time_days >= 0),
    valid_from      date          NOT NULL,
    valid_to        date,
    is_active       boolean       NOT NULL DEFAULT true,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_pr_pir_no UNIQUE (organization_id, info_record_no),
    CONSTRAINT chk_pr_pir_dates CHECK (valid_to IS NULL OR valid_to >= valid_from)
);

CREATE INDEX IF NOT EXISTS idx_pr_pir_vendor_item
    ON pr.purchasing_info_record (organization_id, vendor_id, item_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS po.planned_delivery_cost (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    purchase_order_id uuid        NOT NULL REFERENCES po.purchase_order (id) ON DELETE CASCADE,
    cost_type       varchar(30)   NOT NULL DEFAULT 'Freight'
                    CHECK (cost_type IN ('Freight', 'Insurance', 'Customs', 'Handling', 'Other')),
    description     varchar(200)  NOT NULL DEFAULT '',
    amount          numeric(20,4) NOT NULL DEFAULT 0 CHECK (amount >= 0),
    allocation_method varchar(20) NOT NULL DEFAULT 'ByValue'
                    CHECK (allocation_method IN ('ByValue', 'ByQuantity')),
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_po_pdc_po
    ON po.planned_delivery_cost (purchase_order_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS po.subcontract_component (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    purchase_order_id uuid          NOT NULL REFERENCES po.purchase_order (id) ON DELETE CASCADE,
    po_line_id        uuid          NOT NULL REFERENCES po.po_line (id) ON DELETE CASCADE,
    component_item_id uuid          NOT NULL,
    required_qty      numeric(20,4) NOT NULL DEFAULT 0 CHECK (required_qty > 0),
    issued_qty        numeric(20,4) NOT NULL DEFAULT 0 CHECK (issued_qty >= 0),
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT chk_po_subcontract_issued CHECK (issued_qty <= required_qty)
);

CREATE INDEX IF NOT EXISTS idx_po_subcontract_po
    ON po.subcontract_component (purchase_order_id, po_line_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS po.ers_settlement (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    purchase_order_id uuid          NOT NULL REFERENCES po.purchase_order (id) ON DELETE CASCADE,
    document_no       varchar(50)   NOT NULL,
    base_amount       numeric(20,4) NOT NULL DEFAULT 0,
    delivery_cost_amount numeric(20,4) NOT NULL DEFAULT 0,
    total_amount      numeric(20,4) NOT NULL DEFAULT 0,
    currency_code     varchar(3)    NOT NULL DEFAULT 'IDR',
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    CONSTRAINT uq_po_ers_po UNIQUE (purchase_order_id),
    CONSTRAINT uq_po_ers_doc UNIQUE (organization_id, document_no)
);

ALTER TABLE pr.purchasing_info_record ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON pr.purchasing_info_record;
CREATE POLICY scope_isolation ON pr.purchasing_info_record
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE po.planned_delivery_cost ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON po.planned_delivery_cost;
CREATE POLICY scope_isolation ON po.planned_delivery_cost
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE po.subcontract_component ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON po.subcontract_component;
CREATE POLICY scope_isolation ON po.subcontract_component
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE po.ers_settlement ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON po.ers_settlement;
CREATE POLICY scope_isolation ON po.ers_settlement
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON pr.purchasing_info_record;
CREATE TRIGGER touch_row BEFORE UPDATE ON pr.purchasing_info_record
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON po.planned_delivery_cost;
CREATE TRIGGER touch_row BEFORE UPDATE ON po.planned_delivery_cost
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON po.subcontract_component;
CREATE TRIGGER touch_row BEFORE UPDATE ON po.subcontract_component
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
