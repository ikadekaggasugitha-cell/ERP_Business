-- =============================================================================
-- sales_db 000005: Persist so.sales_quotation & so.sales_quotation_line + quotation_id on so.sales_order
-- =============================================================================

CREATE TABLE so.sales_quotation (
    id              UUID           NOT NULL DEFAULT gen_random_uuid(),
    organization_id UUID           NOT NULL,
    quotation_no    VARCHAR(50)    NOT NULL,
    customer_id     UUID           NOT NULL,
    quotation_date  DATE           NOT NULL,
    valid_until     DATE,
    currency_code   VARCHAR(3)     NOT NULL DEFAULT 'IDR',
    total_amount    NUMERIC(20,4)  NOT NULL DEFAULT 0,
    status          VARCHAR(20)    NOT NULL DEFAULT 'Open',
    sales_order_id  UUID,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),
    created_by      UUID           NOT NULL,
    updated_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_by      UUID,
    deleted_at      TIMESTAMPTZ,
    row_version     INTEGER        NOT NULL DEFAULT 1,
    CONSTRAINT pk_sales_quotation PRIMARY KEY (id),
    CONSTRAINT uq_sales_quotation_no UNIQUE (organization_id, quotation_no),
    CONSTRAINT ck_sales_quotation_status CHECK (status IN ('Open','Converted','Cancelled','Expired'))
);

CREATE TABLE so.sales_quotation_line (
    id              UUID           NOT NULL DEFAULT gen_random_uuid(),
    organization_id UUID           NOT NULL,
    quotation_id    UUID           NOT NULL,
    line_no         INTEGER        NOT NULL,
    item_id         UUID           NOT NULL,
    order_qty       NUMERIC(20,4)  NOT NULL DEFAULT 0,
    unit_price      NUMERIC(20,4)  NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),
    created_by      UUID           NOT NULL,
    updated_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_by      UUID,
    deleted_at      TIMESTAMPTZ,
    row_version     INTEGER        NOT NULL DEFAULT 1,
    CONSTRAINT pk_sales_quotation_line PRIMARY KEY (id),
    CONSTRAINT fk_sq_line_quotation
        FOREIGN KEY (quotation_id) REFERENCES so.sales_quotation (id) ON DELETE CASCADE,
    CONSTRAINT uq_sq_line_no UNIQUE (quotation_id, line_no)
);

ALTER TABLE so.sales_order
    ADD COLUMN IF NOT EXISTS quotation_id UUID;

CREATE INDEX idx_sales_quotation_status ON so.sales_quotation (organization_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_sales_quotation_line_q ON so.sales_quotation_line (quotation_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_sales_order_quotation  ON so.sales_order (quotation_id) WHERE quotation_id IS NOT NULL;

ALTER TABLE so.sales_quotation      ENABLE ROW LEVEL SECURITY;
ALTER TABLE so.sales_quotation_line ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON so.sales_quotation
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE POLICY scope_isolation ON so.sales_quotation_line
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON so.sales_quotation      FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON so.sales_quotation_line FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
