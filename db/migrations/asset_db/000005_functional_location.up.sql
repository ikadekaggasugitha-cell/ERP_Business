-- asset_db — Gelombang 3 Fase 3C: Functional Locations (EAM)

CREATE TABLE IF NOT EXISTS ast.functional_location (
    id                 uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid         NOT NULL,
    code               varchar(50)  NOT NULL,
    name               varchar(150) NOT NULL,
    parent_location_id uuid         REFERENCES ast.functional_location (id),
    plant_org_id       uuid,
    status             varchar(20)  NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Inactive')),
    created_at         timestamptz  NOT NULL DEFAULT now(),
    created_by         uuid         NOT NULL,
    updated_at         timestamptz  NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_ast_functional_location_code UNIQUE (organization_id, code)
);

CREATE INDEX IF NOT EXISTS idx_ast_func_loc_org ON ast.functional_location (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE ast.functional_location ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON ast.functional_location;
CREATE POLICY scope_isolation ON ast.functional_location
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON ast.functional_location;
CREATE TRIGGER touch_row BEFORE UPDATE ON ast.functional_location FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

ALTER TABLE ast.asset ADD COLUMN IF NOT EXISTS functional_location_id uuid REFERENCES ast.functional_location (id);
