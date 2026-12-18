-- coa_db — Wave 6.3: automatic account determination matrix (OBYC/VKOA / BR-S4-002).
-- Replaces the unused JSONB coa.posting_rule (no rows, no callers) with a
-- dimension-matching matrix: transaction key x valuation class x movement type
-- x plant x account assignment group.

DROP TABLE coa.posting_rule;

CREATE TABLE coa.account_determination_matrix (
    id                       uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id          uuid         NOT NULL,
    chart_of_accounts_id     uuid         NOT NULL,
    transaction_key          varchar(20)  NOT NULL,   -- OBYC: BSX/WRX/PRD/GBB; VKOA: ERL/ERF/ERB
    valuation_class          varchar(20),
    movement_type            varchar(10),
    plant_id                 uuid,
    account_assignment_group varchar(50),
    account_id               uuid         NOT NULL,
    is_active                boolean      NOT NULL DEFAULT true,
    created_at               timestamptz  NOT NULL DEFAULT now(),
    created_by               uuid         NOT NULL,
    updated_at               timestamptz  NOT NULL DEFAULT now(),
    updated_by               uuid,
    deleted_at               timestamptz,
    row_version              integer      NOT NULL DEFAULT 1,
    CONSTRAINT pk_account_determination_matrix PRIMARY KEY (id),
    CONSTRAINT fk_adm_coa
        FOREIGN KEY (chart_of_accounts_id) REFERENCES coa.chart_of_accounts (id) ON DELETE CASCADE,
    CONSTRAINT fk_adm_account
        FOREIGN KEY (account_id) REFERENCES coa.account (id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX uq_adm_match
    ON coa.account_determination_matrix
    (organization_id, chart_of_accounts_id, transaction_key, valuation_class, movement_type, plant_id, account_assignment_group)
    NULLS NOT DISTINCT
    WHERE deleted_at IS NULL;
CREATE INDEX idx_adm_lookup
    ON coa.account_determination_matrix (organization_id, chart_of_accounts_id, transaction_key)
    WHERE deleted_at IS NULL;

ALTER TABLE coa.account_determination_matrix ENABLE ROW LEVEL SECURITY;
CREATE POLICY scope_isolation ON coa.account_determination_matrix
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE TRIGGER touch_row BEFORE UPDATE ON coa.account_determination_matrix
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
