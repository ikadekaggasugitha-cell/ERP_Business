-- user_db — Fiori table variants (save view per user + table key)
-- golang-migrate: 000005
CREATE TABLE usr.table_variant (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    user_ref         UUID         NOT NULL,
    table_key        VARCHAR(100) NOT NULL,
    name             VARCHAR(120) NOT NULL,
    filters          JSONB        NOT NULL DEFAULT '{}'::jsonb,
    columns          JSONB        NOT NULL DEFAULT '[]'::jsonb,
    sort             JSONB        NOT NULL DEFAULT '[]'::jsonb,
    is_default       BOOLEAN      NOT NULL DEFAULT false,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_table_variant PRIMARY KEY (id)
);

CREATE INDEX idx_table_variant_user_table
    ON usr.table_variant (organization_id, user_ref, table_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_table_variant_name
    ON usr.table_variant (organization_id, user_ref, table_key, name) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_table_variant_default
    ON usr.table_variant (organization_id, user_ref, table_key) WHERE is_default AND deleted_at IS NULL;

ALTER TABLE usr.table_variant ENABLE ROW LEVEL SECURITY;
CREATE POLICY scope_isolation ON usr.table_variant
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON usr.table_variant
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
