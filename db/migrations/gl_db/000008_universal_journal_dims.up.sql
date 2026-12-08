ALTER TABLE gl.journal_line
    ADD COLUMN IF NOT EXISTS profit_center_id uuid,
    ADD COLUMN IF NOT EXISTS business_partner_id uuid;

CREATE INDEX IF NOT EXISTS ix_gl_jl_profit_center
    ON gl.journal_line (organization_id, profit_center_id)
    WHERE profit_center_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS ix_gl_jl_business_partner
    ON gl.journal_line (organization_id, business_partner_id)
    WHERE business_partner_id IS NOT NULL;
