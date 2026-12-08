-- manufacturing_db — Gelombang 3 Fase 3C: Work Centers & Routing Steps (PP)

CREATE TABLE IF NOT EXISTS mfg.work_center (
    id                    uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id       uuid          NOT NULL,
    code                  varchar(50)   NOT NULL,
    name                  varchar(150)  NOT NULL,
    capacity_hours_per_day numeric(10,2) NOT NULL DEFAULT 8 CHECK (capacity_hours_per_day > 0),
    hourly_rate           numeric(20,4) NOT NULL DEFAULT 0 CHECK (hourly_rate >= 0),
    is_active             boolean       NOT NULL DEFAULT true,
    created_at            timestamptz   NOT NULL DEFAULT now(),
    created_by            uuid          NOT NULL,
    updated_at            timestamptz   NOT NULL DEFAULT now(),
    updated_by            uuid,
    deleted_at            timestamptz,
    row_version           integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_mfg_work_center_code UNIQUE (organization_id, code)
);

CREATE TABLE IF NOT EXISTS mfg.routing_step (
    id                   uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id      uuid          NOT NULL,
    bom_id               uuid          NOT NULL REFERENCES mfg.bill_of_material (id) ON DELETE CASCADE,
    step_no              integer       NOT NULL CHECK (step_no > 0),
    work_center_id       uuid          NOT NULL REFERENCES mfg.work_center (id),
    operation_name       varchar(150)  NOT NULL,
    setup_minutes        numeric(10,2) NOT NULL DEFAULT 0 CHECK (setup_minutes >= 0),
    run_minutes_per_unit numeric(10,2) NOT NULL DEFAULT 0 CHECK (run_minutes_per_unit >= 0),
    created_at           timestamptz   NOT NULL DEFAULT now(),
    created_by           uuid          NOT NULL,
    updated_at           timestamptz   NOT NULL DEFAULT now(),
    updated_by           uuid,
    deleted_at           timestamptz,
    row_version          integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_mfg_routing_bom_step UNIQUE (bom_id, step_no)
);

CREATE INDEX IF NOT EXISTS idx_mfg_work_center_org ON mfg.work_center (organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_mfg_routing_step_bom ON mfg.routing_step (bom_id, step_no) WHERE deleted_at IS NULL;

ALTER TABLE mfg.work_center ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mfg.work_center;
CREATE POLICY scope_isolation ON mfg.work_center
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE mfg.routing_step ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mfg.routing_step;
CREATE POLICY scope_isolation ON mfg.routing_step
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON mfg.work_center;
CREATE TRIGGER touch_row BEFORE UPDATE ON mfg.work_center FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON mfg.routing_step;
CREATE TRIGGER touch_row BEFORE UPDATE ON mfg.routing_step FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
