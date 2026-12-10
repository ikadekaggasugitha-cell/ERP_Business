-- procurement_db — Gelombang 5 Fase 5A: Outline Agreements & Supplier Evaluation (MM)

CREATE TABLE IF NOT EXISTS pr.outline_agreement (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    agreement_no    varchar(50)   NOT NULL,
    vendor_id       uuid          NOT NULL,
    agreement_type  varchar(30)   NOT NULL DEFAULT 'Contract' CHECK (agreement_type IN ('Contract', 'SchedulingAgreement', 'BlanketPO')),
    valid_from      date          NOT NULL,
    valid_to        date          NOT NULL,
    target_value    numeric(20,4) NOT NULL DEFAULT 0 CHECK (target_value > 0),
    consumed_value  numeric(20,4) NOT NULL DEFAULT 0 CHECK (consumed_value >= 0),
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    status          varchar(20)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Exhausted', 'Expired', 'Closed')),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_pr_outline_agreement_no UNIQUE (organization_id, agreement_no),
    CONSTRAINT chk_pr_agreement_dates CHECK (valid_to >= valid_from)
);

CREATE TABLE IF NOT EXISTS pr.supplier_evaluation (
    id              uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid         NOT NULL,
    vendor_id       uuid         NOT NULL,
    eval_period     varchar(20)  NOT NULL,
    otd_score       numeric(5,2) NOT NULL DEFAULT 0 CHECK (otd_score >= 0 AND otd_score <= 100),
    quality_score   numeric(5,2) NOT NULL DEFAULT 0 CHECK (quality_score >= 0 AND quality_score <= 100),
    price_score     numeric(5,2) NOT NULL DEFAULT 0 CHECK (price_score >= 0 AND price_score <= 100),
    overall_score   numeric(5,2) NOT NULL DEFAULT 0 CHECK (overall_score >= 0 AND overall_score <= 100),
    notes           text,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    created_by      uuid         NOT NULL,
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_pr_outline_agreement_org ON pr.outline_agreement (organization_id, vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_pr_supplier_eval_org ON pr.supplier_evaluation (organization_id, vendor_id, eval_period) WHERE deleted_at IS NULL;

ALTER TABLE pr.outline_agreement ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON pr.outline_agreement;
CREATE POLICY scope_isolation ON pr.outline_agreement
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE pr.supplier_evaluation ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON pr.supplier_evaluation;
CREATE POLICY scope_isolation ON pr.supplier_evaluation
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON pr.outline_agreement;
CREATE TRIGGER touch_row BEFORE UPDATE ON pr.outline_agreement FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON pr.supplier_evaluation;
CREATE TRIGGER touch_row BEFORE UPDATE ON pr.supplier_evaluation FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
