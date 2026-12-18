-- =============================================================================
-- gl_db — Wave 6.1 Document Splitting
-- BR-S4-001: balance-sheet lines are split proportionally per Profit Center
-- using a zero-balance clearing account when a residual is needed.
-- =============================================================================

CREATE TABLE IF NOT EXISTS gl.document_split_rule (
    id                  UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     UUID          NOT NULL,
    account_id          UUID          NOT NULL,   -- logical ref coa_db (balance sheet)
    clearing_account_id UUID          NOT NULL,   -- logical ref coa_db (zero-balance clearing)
    is_active           BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by          UUID          NOT NULL,
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by          UUID,
    deleted_at          TIMESTAMPTZ,
    row_version         INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_document_split_rule PRIMARY KEY (id),
    CONSTRAINT ck_document_split_rule_accounts CHECK (account_id <> clearing_account_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_document_split_rule_account
    ON gl.document_split_rule (organization_id, account_id) WHERE deleted_at IS NULL;

ALTER TABLE gl.document_split_rule ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS scope_isolation ON gl.document_split_rule;
CREATE POLICY scope_isolation ON gl.document_split_rule
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON gl.document_split_rule;
CREATE TRIGGER touch_row BEFORE UPDATE ON gl.document_split_rule
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
