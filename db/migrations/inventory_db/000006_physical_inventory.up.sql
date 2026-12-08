-- inventory_db — Gelombang 3 Fase 3C: Physical Inventory / Stock Opname (IM)

CREATE TABLE IF NOT EXISTS inv.physical_count (
    id              uuid        NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid        NOT NULL,
    count_no        varchar(50) NOT NULL,
    warehouse_id    uuid        NOT NULL REFERENCES inv.warehouse (id),
    count_date      date        NOT NULL,
    status          varchar(20) NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft', 'Counted', 'Posted')),
    notes           text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      uuid        NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer     NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_physical_count_no UNIQUE (organization_id, count_no)
);

CREATE TABLE IF NOT EXISTS inv.physical_count_line (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    physical_count_id uuid          NOT NULL REFERENCES inv.physical_count (id) ON DELETE CASCADE,
    item_id           uuid          NOT NULL,
    system_qty        numeric(20,4) NOT NULL DEFAULT 0,
    counted_qty       numeric(20,4) NOT NULL DEFAULT 0 CHECK (counted_qty >= 0),
    variance_qty      numeric(20,4) NOT NULL DEFAULT 0,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_inv_physical_count_line_item UNIQUE (physical_count_id, item_id)
);

CREATE INDEX IF NOT EXISTS idx_inv_physical_count_org_status ON inv.physical_count (organization_id, status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_inv_physical_count_line_cnt ON inv.physical_count_line (physical_count_id) WHERE deleted_at IS NULL;

ALTER TABLE inv.physical_count ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.physical_count;
CREATE POLICY scope_isolation ON inv.physical_count
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE inv.physical_count_line ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON inv.physical_count_line;
CREATE POLICY scope_isolation ON inv.physical_count_line
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON inv.physical_count;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.physical_count FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON inv.physical_count_line;
CREATE TRIGGER touch_row BEFORE UPDATE ON inv.physical_count_line FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
