-- dimension_db — Gelombang 4 Fase 4C: CO Internal Orders

CREATE TABLE IF NOT EXISTS cc.internal_order (
    id                          uuid          NOT NULL DEFAULT gen_random_uuid(),
    organization_id             uuid          NOT NULL,
    order_no                    varchar(50)   NOT NULL,
    name                        varchar(150)  NOT NULL,
    order_type                  varchar(30)   NOT NULL CHECK (order_type IN ('Event', 'R&D', 'CapEx', 'Maintenance', 'Campaign')),
    responsible_cost_center_id  uuid          REFERENCES cc.cost_center (id),
    budget_amount               numeric(20,4) NOT NULL DEFAULT 0 CHECK (budget_amount >= 0),
    actual_amount               numeric(20,4) NOT NULL DEFAULT 0 CHECK (actual_amount >= 0),
    status                      varchar(20)   NOT NULL DEFAULT 'Open' CHECK (status IN ('Open', 'Released', 'Settled', 'Closed')),
    created_at                  timestamptz   NOT NULL DEFAULT now(),
    created_by                  uuid          NOT NULL,
    updated_at                  timestamptz   NOT NULL DEFAULT now(),
    updated_by                  uuid,
    deleted_at                  timestamptz,
    row_version                 integer       NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_cc_internal_order_no UNIQUE (organization_id, order_no)
);

CREATE INDEX IF NOT EXISTS idx_cc_internal_order_org_status ON cc.internal_order (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE cc.internal_order ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON cc.internal_order;
CREATE POLICY scope_isolation ON cc.internal_order
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON cc.internal_order;
CREATE TRIGGER touch_row BEFORE UPDATE ON cc.internal_order FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
