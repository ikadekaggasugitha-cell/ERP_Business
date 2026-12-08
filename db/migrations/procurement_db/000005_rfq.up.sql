-- procurement_db — Gelombang 3 Fase 3C: RFQ & Vendor Quote Comparison (MM)

CREATE TABLE IF NOT EXISTS pr.rfq (
    id                      uuid         NOT NULL DEFAULT gen_random_uuid(),
    organization_id         uuid         NOT NULL,
    rfq_no                  varchar(50)  NOT NULL,
    purchase_requisition_id uuid         REFERENCES pr.purchase_requisition (id),
    title                   varchar(200) NOT NULL,
    deadline_date           date,
    status                  varchar(20)  NOT NULL DEFAULT 'Open' CHECK (status IN ('Open', 'Awarded', 'Closed')),
    awarded_vendor_id       uuid,
    awarded_po_id           uuid         REFERENCES po.purchase_order (id),
    created_at              timestamptz  NOT NULL DEFAULT now(),
    created_by              uuid         NOT NULL,
    updated_at              timestamptz  NOT NULL DEFAULT now(),
    updated_by              uuid,
    deleted_at              timestamptz,
    row_version             integer      NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_pr_rfq_no UNIQUE (organization_id, rfq_no)
);

CREATE TABLE IF NOT EXISTS pr.rfq_quote (
    id                uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   uuid          NOT NULL,
    rfq_id            uuid          NOT NULL REFERENCES pr.rfq (id) ON DELETE CASCADE,
    vendor_id         uuid          NOT NULL,
    item_id           uuid          NOT NULL,
    quoted_qty        numeric(20,4) NOT NULL DEFAULT 0 CHECK (quoted_qty > 0),
    quoted_unit_price numeric(20,4) NOT NULL DEFAULT 0 CHECK (quoted_unit_price >= 0),
    lead_time_days    integer       NOT NULL DEFAULT 0 CHECK (lead_time_days >= 0),
    notes             text,
    is_winner         boolean       NOT NULL DEFAULT false,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    created_by        uuid          NOT NULL,
    updated_at        timestamptz   NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    row_version       integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_pr_rfq_org_status ON pr.rfq (organization_id, status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_pr_rfq_quote_rfq ON pr.rfq_quote (rfq_id, vendor_id) WHERE deleted_at IS NULL;

ALTER TABLE pr.rfq ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON pr.rfq;
CREATE POLICY scope_isolation ON pr.rfq
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

ALTER TABLE pr.rfq_quote ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON pr.rfq_quote;
CREATE POLICY scope_isolation ON pr.rfq_quote
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON pr.rfq;
CREATE TRIGGER touch_row BEFORE UPDATE ON pr.rfq FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON pr.rfq_quote;
CREATE TRIGGER touch_row BEFORE UPDATE ON pr.rfq_quote FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
