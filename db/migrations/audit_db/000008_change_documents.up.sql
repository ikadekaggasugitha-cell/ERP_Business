-- =============================================================================
-- audit_db — Change Documents (BR-S4-008): field-level before/after values
-- written atomically with audit.audit_log for master data mutations.
-- =============================================================================

CREATE TABLE audit.change_document_header (
    id              uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid         NOT NULL,
    audit_log_id    uuid         NOT NULL,
    entity_type     varchar(100) NOT NULL,
    entity_id       uuid,
    change_type     char(1)      NOT NULL CHECK (change_type IN ('I', 'U', 'D')),
    action          varchar(150) NOT NULL,
    actor_id        uuid,
    correlation_id  uuid         NOT NULL,
    occurred_at     timestamptz  NOT NULL,
    reason          text,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);

CREATE INDEX idx_cdh_org_occurred ON audit.change_document_header (organization_id, occurred_at DESC);
CREATE INDEX idx_cdh_org_entity   ON audit.change_document_header (organization_id, entity_type, entity_id);
CREATE INDEX idx_cdh_audit_log    ON audit.change_document_header (audit_log_id);

CREATE TABLE audit.change_document_item (
    id              uuid         NOT NULL DEFAULT gen_random_uuid(),
    header_id       uuid         NOT NULL REFERENCES audit.change_document_header(id) ON DELETE CASCADE,
    organization_id uuid         NOT NULL,
    field_name      varchar(150) NOT NULL,
    old_value       text,
    new_value       text,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);

CREATE INDEX idx_cdi_header ON audit.change_document_item (header_id);
CREATE INDEX idx_cdi_org    ON audit.change_document_item (organization_id);

ALTER TABLE audit.change_document_header ENABLE ROW LEVEL SECURITY;
CREATE POLICY scope_isolation ON audit.change_document_header
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE audit.change_document_item ENABLE ROW LEVEL SECURITY;
CREATE POLICY scope_isolation ON audit.change_document_item
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));
