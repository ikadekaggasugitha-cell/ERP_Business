-- asset_db 000006 — PM: Equipment BOM (parent asset + component lines)

CREATE TABLE IF NOT EXISTS ast.equipment_bom (
    id              uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid         NOT NULL,
    parent_asset_id uuid         NOT NULL REFERENCES ast.asset (id) ON DELETE CASCADE,
    bom_no          varchar(50)  NOT NULL,
    description     text,
    status          varchar(20)  NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Inactive')),
    created_at      timestamptz  NOT NULL DEFAULT now(),
    created_by      uuid         NOT NULL,
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_ast_equipment_bom_no UNIQUE (organization_id, bom_no)
);

CREATE INDEX IF NOT EXISTS idx_ast_equipment_bom_parent
    ON ast.equipment_bom (organization_id, parent_asset_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS ast.equipment_bom_line (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    bom_id             uuid          NOT NULL REFERENCES ast.equipment_bom (id) ON DELETE CASCADE,
    line_no            integer       NOT NULL CHECK (line_no > 0),
    component_asset_id uuid          REFERENCES ast.asset (id),
    component_item_id  uuid,
    quantity           numeric(20,4) NOT NULL CHECK (quantity > 0),
    uom                varchar(20)   NOT NULL DEFAULT 'PCS',
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_ast_equipment_bom_line UNIQUE (bom_id, line_no)
);

CREATE INDEX IF NOT EXISTS idx_ast_equipment_bom_line_bom
    ON ast.equipment_bom_line (bom_id, line_no) WHERE deleted_at IS NULL;

ALTER TABLE ast.equipment_bom ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON ast.equipment_bom;
CREATE POLICY scope_isolation ON ast.equipment_bom
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE ast.equipment_bom_line ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON ast.equipment_bom_line;
CREATE POLICY scope_isolation ON ast.equipment_bom_line
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON ast.equipment_bom;
CREATE TRIGGER touch_row BEFORE UPDATE ON ast.equipment_bom FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON ast.equipment_bom_line;
CREATE TRIGGER touch_row BEFORE UPDATE ON ast.equipment_bom_line FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
