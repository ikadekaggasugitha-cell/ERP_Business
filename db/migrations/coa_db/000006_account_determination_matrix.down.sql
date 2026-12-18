-- coa_db — rollback Wave 6.3: restore coa.posting_rule and drop the matrix.

DROP TABLE coa.account_determination_matrix;

CREATE TABLE coa.posting_rule (
    id                    UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id       UUID          NOT NULL,
    chart_of_accounts_id  UUID          NOT NULL,
    source_module         VARCHAR(50)   NOT NULL,
    event_key             VARCHAR(100)  NOT NULL,
    debit_account_rule    JSONB         NOT NULL,
    credit_account_rule   JSONB         NOT NULL,
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by            UUID          NOT NULL,
    updated_at            TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by            UUID,
    deleted_at            TIMESTAMPTZ,
    row_version           INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_posting_rule PRIMARY KEY (id),
    CONSTRAINT uq_posting_rule UNIQUE (chart_of_accounts_id, source_module, event_key),
    CONSTRAINT fk_posting_rule_coa
        FOREIGN KEY (chart_of_accounts_id) REFERENCES coa.chart_of_accounts (id) ON DELETE CASCADE
);

CREATE INDEX idx_posting_rule_source ON coa.posting_rule (organization_id, source_module);
CREATE INDEX idx_posting_rule_debit  ON coa.posting_rule USING gin (debit_account_rule);
CREATE INDEX idx_posting_rule_credit ON coa.posting_rule USING gin (credit_account_rule);

ALTER TABLE coa.posting_rule ENABLE ROW LEVEL SECURITY;
CREATE POLICY scope_isolation ON coa.posting_rule
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE TRIGGER touch_row BEFORE UPDATE ON coa.posting_rule
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
