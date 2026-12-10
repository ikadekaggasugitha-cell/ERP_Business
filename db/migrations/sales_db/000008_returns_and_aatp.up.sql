-- sales_db — Gelombang 5 Fase 5A: Sales Returns (RMA / Credit-Debit Memo)

CREATE TABLE IF NOT EXISTS so.sales_return (
    id              uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id uuid          NOT NULL,
    rma_no          varchar(50)   NOT NULL,
    sales_order_id  uuid          REFERENCES so.sales_order (id),
    customer_id     uuid          NOT NULL,
    return_type     varchar(20)   NOT NULL DEFAULT 'RMA' CHECK (return_type IN ('RMA', 'CreditMemo', 'DebitMemo')),
    reason          text          NOT NULL DEFAULT '',
    tax_invoice_no  varchar(60),
    total_amount    numeric(20,4) NOT NULL DEFAULT 0 CHECK (total_amount >= 0),
    currency_code   varchar(3)    NOT NULL DEFAULT 'IDR',
    status          varchar(20)   NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft', 'Approved', 'Completed', 'Cancelled')),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    created_by      uuid          NOT NULL,
    updated_at      timestamptz   NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    row_version     integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_so_sales_return_no UNIQUE (organization_id, rma_no)
);

CREATE INDEX IF NOT EXISTS idx_so_sales_return_org ON so.sales_return (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE so.sales_return ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON so.sales_return;
CREATE POLICY scope_isolation ON so.sales_return
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON so.sales_return;
CREATE TRIGGER touch_row BEFORE UPDATE ON so.sales_return FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
