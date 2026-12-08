DROP INDEX IF EXISTS gl.ix_gl_jl_business_partner;
DROP INDEX IF EXISTS gl.ix_gl_jl_profit_center;

ALTER TABLE gl.journal_line
    DROP COLUMN IF EXISTS business_partner_id,
    DROP COLUMN IF EXISTS profit_center_id;
