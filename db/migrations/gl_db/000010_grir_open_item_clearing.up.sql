-- =============================================================================
-- gl_db — Wave 6.2 GR/IR Clearing (MR11), Open Item Clearing, Realized FX & Skonto
-- BR-S4-002 + BLUEPRINT Wave 6.2
-- =============================================================================

CREATE TABLE IF NOT EXISTS gl.gr_ir_clearing (
    id                UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id   UUID          NOT NULL,
    goods_receipt_id  UUID,
    goods_receipt_ref VARCHAR(100)  NOT NULL,
    po_ref            VARCHAR(100),
    vendor_id         UUID,
    currency_code     VARCHAR(3)    NOT NULL DEFAULT 'IDR',
    exchange_rate     NUMERIC(20,8) NOT NULL DEFAULT 1,
    receipt_amount    NUMERIC(20,4) NOT NULL DEFAULT 0,
    cleared_amount    NUMERIC(20,4) NOT NULL DEFAULT 0,
    remaining_amount  NUMERIC(20,4) NOT NULL DEFAULT 0,
    receipt_date      DATE          NOT NULL,
    journal_entry_id  UUID,
    status            VARCHAR(20)   NOT NULL DEFAULT 'Open',
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by        UUID          NOT NULL,
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by        UUID,
    deleted_at        TIMESTAMPTZ,
    row_version       INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_gr_ir_clearing PRIMARY KEY (id),
    CONSTRAINT ck_gr_ir_clearing_status CHECK (status IN ('Open', 'PartiallyCleared', 'Cleared', 'WrittenOff')),
    CONSTRAINT ck_gr_ir_clearing_amounts CHECK (receipt_amount >= 0 AND cleared_amount >= 0 AND remaining_amount >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_gr_ir_clearing_gr_ref
    ON gl.gr_ir_clearing (organization_id, goods_receipt_ref) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_gr_ir_clearing_org_status
    ON gl.gr_ir_clearing (organization_id, status) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_gr_ir_clearing_vendor
    ON gl.gr_ir_clearing (organization_id, vendor_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS gl.open_item (
    id                          UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id             UUID          NOT NULL,
    account_id                  UUID          NOT NULL,
    source_module               VARCHAR(20)   NOT NULL,
    source_document_id          UUID,
    source_document_ref         VARCHAR(100)  NOT NULL,
    side                        VARCHAR(10)   NOT NULL,
    journal_entry_id            UUID,
    line_no                     INTEGER,
    currency_code               VARCHAR(3)    NOT NULL DEFAULT 'IDR',
    exchange_rate               NUMERIC(20,8) NOT NULL DEFAULT 1,
    original_amount             NUMERIC(20,4) NOT NULL DEFAULT 0,
    remaining_amount            NUMERIC(20,4) NOT NULL DEFAULT 0,
    original_functional_amount  NUMERIC(20,4) NOT NULL DEFAULT 0,
    remaining_functional_amount NUMERIC(20,4) NOT NULL DEFAULT 0,
    business_partner_id         UUID,
    due_date                    DATE,
    status                      VARCHAR(20)   NOT NULL DEFAULT 'Open',
    created_at                  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by                  UUID          NOT NULL,
    updated_at                  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by                  UUID,
    deleted_at                  TIMESTAMPTZ,
    row_version                 INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_open_item PRIMARY KEY (id),
    CONSTRAINT ck_open_item_module CHECK (source_module IN ('AP', 'AR', 'GRIR')),
    CONSTRAINT ck_open_item_side CHECK (side IN ('Debit', 'Credit')),
    CONSTRAINT ck_open_item_status CHECK (status IN ('Open', 'PartiallyCleared', 'Cleared')),
    CONSTRAINT ck_open_item_amounts CHECK (
        original_amount >= 0 AND remaining_amount >= 0
        AND original_functional_amount >= 0 AND remaining_functional_amount >= 0
    )
);

CREATE INDEX IF NOT EXISTS idx_open_item_org_status
    ON gl.open_item (organization_id, status) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_open_item_source
    ON gl.open_item (organization_id, source_module, source_document_ref) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_open_item_account
    ON gl.open_item (organization_id, account_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS gl.clearing_document (
    id                  UUID          NOT NULL DEFAULT gen_random_uuid(),
    organization_id     UUID          NOT NULL,
    open_item_id        UUID          NOT NULL,
    gr_ir_clearing_id   UUID,
    clearing_type       VARCHAR(20)   NOT NULL,
    clearing_date       DATE          NOT NULL,
    source_document_ref VARCHAR(100),
    journal_entry_id    UUID,
    fx_journal_entry_id UUID,
    clearing_amount     NUMERIC(20,4) NOT NULL DEFAULT 0,
    discount_amount     NUMERIC(20,4) NOT NULL DEFAULT 0,
    functional_amount   NUMERIC(20,4) NOT NULL DEFAULT 0,
    remaining_amount    NUMERIC(20,4) NOT NULL DEFAULT 0,
    fx_gain_loss_amount NUMERIC(20,4) NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT now(),
    created_by          UUID          NOT NULL,
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_by          UUID,
    deleted_at          TIMESTAMPTZ,
    row_version         INTEGER       NOT NULL DEFAULT 1,
    CONSTRAINT pk_clearing_document PRIMARY KEY (id),
    CONSTRAINT ck_clearing_document_type CHECK (clearing_type IN ('GRIR_INVOICE', 'GRIR_WRITEOFF', 'PAYMENT', 'MANUAL')),
    CONSTRAINT ck_clearing_document_amounts CHECK (
        clearing_amount >= 0 AND discount_amount >= 0 AND functional_amount >= 0
    )
);

CREATE INDEX IF NOT EXISTS idx_clearing_document_item
    ON gl.clearing_document (open_item_id) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_clearing_document_org_date
    ON gl.clearing_document (organization_id, clearing_date DESC) WHERE deleted_at IS NULL;

ALTER TABLE gl.gr_ir_clearing   ENABLE ROW LEVEL SECURITY;
ALTER TABLE gl.open_item        ENABLE ROW LEVEL SECURITY;
ALTER TABLE gl.clearing_document ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS scope_isolation ON gl.gr_ir_clearing;
CREATE POLICY scope_isolation ON gl.gr_ir_clearing
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP POLICY IF EXISTS scope_isolation ON gl.open_item;
CREATE POLICY scope_isolation ON gl.open_item
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP POLICY IF EXISTS scope_isolation ON gl.clearing_document;
CREATE POLICY scope_isolation ON gl.clearing_document
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON gl.gr_ir_clearing;
CREATE TRIGGER touch_row BEFORE UPDATE ON gl.gr_ir_clearing
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON gl.open_item;
CREATE TRIGGER touch_row BEFORE UPDATE ON gl.open_item
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

DROP TRIGGER IF EXISTS touch_row ON gl.clearing_document;
CREATE TRIGGER touch_row BEFORE UPDATE ON gl.clearing_document
    FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
