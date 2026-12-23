-- =============================================================================
-- masterdata_db — Wave 6.5 Business Partner Roles & Partner Functions
-- BLUEPRINT §8.2.1 Wave 6 butir 5: md.party_role & md.partner_function
-- =============================================================================

CREATE TABLE md.party_role (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    party_id         UUID         NOT NULL,
    role_code        VARCHAR(30)  NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_party_role PRIMARY KEY (id),
    CONSTRAINT fk_party_role_party
        FOREIGN KEY (party_id) REFERENCES md.party (id) ON DELETE RESTRICT,
    CONSTRAINT ck_party_role_code CHECK (role_code IN ('CUSTOMER', 'VENDOR', 'EMPLOYEE', 'BANK'))
);

CREATE UNIQUE INDEX uq_party_role_active
    ON md.party_role (organization_id, party_id, role_code) WHERE deleted_at IS NULL;
CREATE INDEX idx_party_role_party
    ON md.party_role (party_id) WHERE deleted_at IS NULL;

CREATE TABLE md.partner_function (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    party_id         UUID         NOT NULL,
    function_code    VARCHAR(20)  NOT NULL,
    partner_id       UUID         NOT NULL,
    is_default       BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_partner_function PRIMARY KEY (id),
    CONSTRAINT fk_partner_function_party
        FOREIGN KEY (party_id) REFERENCES md.party (id) ON DELETE RESTRICT,
    CONSTRAINT fk_partner_function_partner
        FOREIGN KEY (partner_id) REFERENCES md.party (id) ON DELETE RESTRICT,
    CONSTRAINT ck_partner_function_code CHECK (function_code IN ('SOLD_TO', 'SHIP_TO', 'BILL_TO', 'PAYER'))
);

CREATE UNIQUE INDEX uq_partner_function_active
    ON md.partner_function (organization_id, party_id, function_code, partner_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_partner_function_default
    ON md.partner_function (organization_id, party_id, function_code) WHERE is_default AND deleted_at IS NULL;
CREATE INDEX idx_partner_function_party
    ON md.partner_function (party_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_partner_function_partner
    ON md.partner_function (partner_id) WHERE deleted_at IS NULL;

ALTER TABLE md.party_role ENABLE ROW LEVEL SECURITY;
ALTER TABLE md.partner_function ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON md.party_role
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON md.partner_function
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON md.party_role
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON md.partner_function
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
