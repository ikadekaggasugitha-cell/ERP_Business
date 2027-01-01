-- =============================================================================
-- masterdata_db — Material Master Multi-View & LO-VC
-- BLUEPRINT §8.2.1 butir 2: md.item_plant_view, md.item_variant_characteristic
-- =============================================================================

CREATE TABLE IF NOT EXISTS md.item_plant_view (
    id               UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID          NOT NULL,
    item_id          UUID          NOT NULL REFERENCES md.item (id) ON DELETE CASCADE,
    view_scope       VARCHAR(20)   NOT NULL,
    plant_id         UUID,
    sales_org_id     UUID,
    warehouse_id     UUID,
    mrp_type         VARCHAR(10)   NOT NULL DEFAULT 'MRP',
    procurement_type VARCHAR(15)   NOT NULL DEFAULT 'External',
    lead_time_days   INTEGER       NOT NULL DEFAULT 0 CHECK (lead_time_days >= 0),
    safety_stock     NUMERIC(20,4) NOT NULL DEFAULT 0 CHECK (safety_stock >= 0),
    storage_group    VARCHAR(30),
    price_group      VARCHAR(30),
    is_active        BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by       UUID          NOT NULL,
    updated_at       TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_item_plant_view PRIMARY KEY (id),
    CONSTRAINT ck_item_plant_view_scope CHECK (view_scope IN ('Plant', 'SalesOrg', 'Warehouse')),
    CONSTRAINT ck_item_plant_view_target CHECK (
        (view_scope = 'Plant' AND plant_id IS NOT NULL AND sales_org_id IS NULL AND warehouse_id IS NULL) OR
        (view_scope = 'SalesOrg' AND sales_org_id IS NOT NULL AND plant_id IS NULL AND warehouse_id IS NULL) OR
        (view_scope = 'Warehouse' AND warehouse_id IS NOT NULL AND plant_id IS NULL AND sales_org_id IS NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_item_plant_view_active
    ON md.item_plant_view (organization_id, item_id, view_scope, COALESCE(plant_id, sales_org_id, warehouse_id))
    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_item_plant_view_item
    ON md.item_plant_view (item_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS md.item_variant_characteristic (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    item_id            UUID         NOT NULL REFERENCES md.item (id) ON DELETE CASCADE,
    characteristic_name  VARCHAR(100) NOT NULL,
    characteristic_value VARCHAR(200) NOT NULL,
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    deleted_at         TIMESTAMPTZ,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_item_variant_characteristic PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_item_variant_characteristic_active
    ON md.item_variant_characteristic (organization_id, item_id, characteristic_name, characteristic_value)
    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_item_variant_characteristic_item
    ON md.item_variant_characteristic (item_id) WHERE deleted_at IS NULL;

ALTER TABLE md.item_plant_view ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON md.item_plant_view;
CREATE POLICY scope_isolation ON md.item_plant_view
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE md.item_variant_characteristic ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON md.item_variant_characteristic;
CREATE POLICY scope_isolation ON md.item_variant_characteristic
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON md.item_plant_view;
CREATE TRIGGER touch_row BEFORE UPDATE ON md.item_plant_view
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON md.item_variant_characteristic;
CREATE TRIGGER touch_row BEFORE UPDATE ON md.item_variant_characteristic
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
