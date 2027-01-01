-- maintenance_db 000007 — PM: Measuring Points & Counters (machine hours/km)

CREATE TABLE IF NOT EXISTS mnt.measuring_point (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    code            varchar(50)   NOT NULL,
    name            varchar(150)  NOT NULL,
    asset_ref       uuid          NOT NULL,
    point_type      varchar(20)   NOT NULL DEFAULT 'MachineHours'
        CHECK (point_type IN ('MachineHours', 'Kilometers', 'Counter', 'Gauge')),
    unit            varchar(20)   NOT NULL DEFAULT 'h',
    current_value   numeric(20,4) NOT NULL DEFAULT 0 CHECK (current_value >= 0),
    status          varchar(20)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Inactive')),
    description     text,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_mnt_measuring_point_code UNIQUE (organization_id, code)
);

CREATE INDEX IF NOT EXISTS idx_mnt_measuring_point_asset
    ON mnt.measuring_point (organization_id, asset_ref) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS mnt.measurement_reading (
    id                 uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id    uuid          NOT NULL,
    measuring_point_id uuid          NOT NULL REFERENCES mnt.measuring_point (id) ON DELETE CASCADE,
    reading_value      numeric(20,4) NOT NULL CHECK (reading_value >= 0),
    delta_value        numeric(20,4) NOT NULL DEFAULT 0 CHECK (delta_value >= 0),
    reading_at         timestamptz   NOT NULL DEFAULT now(),
    recorded_by        uuid          NOT NULL,
    notes              text,
    created_at         timestamptz   NOT NULL DEFAULT now(),
    created_by         uuid          NOT NULL,
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    row_version        integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_mnt_measurement_reading_point
    ON mnt.measurement_reading (measuring_point_id, reading_at DESC) WHERE deleted_at IS NULL;

ALTER TABLE mnt.measuring_point ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mnt.measuring_point;
CREATE POLICY scope_isolation ON mnt.measuring_point
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE mnt.measurement_reading ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mnt.measurement_reading;
CREATE POLICY scope_isolation ON mnt.measurement_reading
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON mnt.measuring_point;
CREATE TRIGGER touch_row BEFORE UPDATE ON mnt.measuring_point FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
DROP TRIGGER IF EXISTS touch_row ON mnt.measurement_reading;
CREATE TRIGGER touch_row BEFORE UPDATE ON mnt.measurement_reading FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
