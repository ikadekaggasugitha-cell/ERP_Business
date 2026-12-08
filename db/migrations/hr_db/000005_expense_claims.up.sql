-- hr_db — Gelombang 3 Fase 3C: Travel & Expense Claims (HCM)

CREATE TABLE IF NOT EXISTS hr.expense_claim (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    claim_no        varchar(50)   NOT NULL,
    employee_id     uuid          NOT NULL REFERENCES hr.employee (id),
    claim_date      date          NOT NULL,
    category        varchar(30)   NOT NULL CHECK (category IN ('Travel', 'Meals', 'Lodging', 'Transport', 'Other')),
    description     text          NOT NULL,
    amount          numeric(20,4) NOT NULL DEFAULT 0 CHECK (amount > 0),
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    receipt_ref     varchar(200),
    status          varchar(20)   NOT NULL DEFAULT 'Submitted' CHECK (status IN ('Submitted', 'Approved', 'Rejected', 'Reimbursed')),
    approved_by     uuid,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_hr_expense_claim_no UNIQUE (organization_id, claim_no)
);

CREATE INDEX IF NOT EXISTS idx_hr_expense_claim_org_status ON hr.expense_claim (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE hr.expense_claim ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON hr.expense_claim;
CREATE POLICY scope_isolation ON hr.expense_claim
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON hr.expense_claim;
CREATE TRIGGER touch_row BEFORE UPDATE ON hr.expense_claim FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
