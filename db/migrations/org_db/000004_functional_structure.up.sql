-- =============================================================================
-- org_db — Wave 6.4 Enterprise Structure Functional Mapping
-- BLUEPRINT §8.2.1 Wave 6 butir 4: org.functional_unit & org.functional_assignment
-- =============================================================================

CREATE TABLE org.functional_unit (
    id                   UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id      UUID         NOT NULL,
    unit_type            VARCHAR(30)  NOT NULL,
    code                 VARCHAR(50)  NOT NULL,
    name                 VARCHAR(200) NOT NULL,
    organization_ref_id  UUID,
    is_active            BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by           UUID         NOT NULL,
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by           UUID,
    deleted_at           TIMESTAMPTZ,
    row_version          INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_functional_unit PRIMARY KEY (id),
    CONSTRAINT uq_functional_unit_org_type_code UNIQUE (organization_id, unit_type, code),
    CONSTRAINT fk_functional_unit_org
        FOREIGN KEY (organization_ref_id) REFERENCES org.organization (id) ON DELETE RESTRICT,
    CONSTRAINT ck_functional_unit_type CHECK (unit_type IN (
        'COMPANY_CODE', 'CONTROLLING_AREA', 'CREDIT_CONTROL_AREA', 'PLANT',
        'STORAGE_LOCATION', 'PURCHASING_ORG', 'SALES_ORG', 'DISTRIBUTION_CHANNEL',
        'SHIPPING_POINT'
    ))
);

CREATE TABLE org.functional_assignment (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    assignment_type  VARCHAR(40)  NOT NULL,
    source_unit_id   UUID         NOT NULL,
    target_unit_id   UUID         NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_functional_assignment PRIMARY KEY (id),
    CONSTRAINT uq_functional_assignment
        UNIQUE (organization_id, assignment_type, source_unit_id, target_unit_id),
    CONSTRAINT fk_functional_assignment_source
        FOREIGN KEY (source_unit_id) REFERENCES org.functional_unit (id) ON DELETE RESTRICT,
    CONSTRAINT fk_functional_assignment_target
        FOREIGN KEY (target_unit_id) REFERENCES org.functional_unit (id) ON DELETE RESTRICT,
    CONSTRAINT ck_functional_assignment_not_self CHECK (source_unit_id <> target_unit_id),
    CONSTRAINT ck_functional_assignment_type CHECK (assignment_type IN (
        'COMPANY_CODE_CONTROLLING_AREA', 'COMPANY_CODE_CREDIT_CONTROL_AREA',
        'COMPANY_CODE_PLANT', 'PLANT_STORAGE_LOCATION', 'PLANT_PURCHASING_ORG',
        'PLANT_SALES_ORG', 'PLANT_SHIPPING_POINT', 'SALES_ORG_DISTRIBUTION_CHANNEL'
    ))
);

CREATE INDEX idx_functional_unit_type
    ON org.functional_unit (organization_id, unit_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_functional_unit_ref
    ON org.functional_unit (organization_ref_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_functional_assignment_source
    ON org.functional_assignment (source_unit_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_functional_assignment_target
    ON org.functional_assignment (target_unit_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_functional_assignment_org_type
    ON org.functional_assignment (organization_id, assignment_type) WHERE deleted_at IS NULL;

ALTER TABLE org.functional_unit ENABLE ROW LEVEL SECURITY;
ALTER TABLE org.functional_assignment ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON org.functional_unit
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON org.functional_assignment
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON org.functional_unit
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON org.functional_assignment
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
