-- =============================================================================
-- notification_db — Notification & Webhook Engine (SVC-035)
-- Standards DBS-001..016: RLS app.org_scope, tg_touch_row(), Outbox + Inbox.
-- golang-migrate: 000001_init.up.sql
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS btree_gin;

CREATE OR REPLACE FUNCTION public.tg_touch_row()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at  := now();
  NEW.row_version := COALESCE(OLD.row_version, 0) + 1;
  RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.current_org_scope()
RETURNS uuid[] LANGUAGE sql STABLE AS $$
  SELECT NULLIF(current_setting('app.org_scope', true), '')::uuid[];
$$;

CREATE SCHEMA IF NOT EXISTS ntf;

CREATE TABLE ntf.notification_template (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    code             VARCHAR(80)  NOT NULL,
    channel          VARCHAR(20)  NOT NULL, -- EMAIL | WHATSAPP | PUSH
    subject_template VARCHAR(250) NOT NULL,
    body_template    TEXT         NOT NULL,
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_notification_template PRIMARY KEY (id),
    CONSTRAINT uq_ntf_template_code UNIQUE (organization_id, code, channel)
);

CREATE TABLE ntf.notification_message (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    template_code    VARCHAR(80),
    channel          VARCHAR(20)  NOT NULL,
    recipient        VARCHAR(255) NOT NULL,
    subject          VARCHAR(250) NOT NULL,
    body             TEXT         NOT NULL,
    status           VARCHAR(30)  NOT NULL DEFAULT 'Queued', -- Queued | Sent | Failed
    attempt_count    INTEGER      NOT NULL DEFAULT 0,
    last_error       TEXT,
    sent_at          TIMESTAMPTZ,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_notification_message PRIMARY KEY (id)
);

CREATE TABLE ntf.webhook_endpoint (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    name             VARCHAR(120) NOT NULL,
    target_url       VARCHAR(500) NOT NULL,
    event_types      TEXT[]       NOT NULL DEFAULT '{}',
    signing_secret   VARCHAR(255) NOT NULL,
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    timeout_ms       INTEGER      NOT NULL DEFAULT 5000,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_webhook_endpoint PRIMARY KEY (id)
);

CREATE TABLE ntf.webhook_delivery (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    endpoint_id      UUID         NOT NULL REFERENCES ntf.webhook_endpoint(id) ON DELETE CASCADE,
    event_id         UUID         NOT NULL,
    event_type       VARCHAR(150) NOT NULL,
    payload          JSONB        NOT NULL,
    signature_hmac   VARCHAR(100) NOT NULL,
    status           VARCHAR(30)  NOT NULL DEFAULT 'Pending', -- Pending | Delivered | Retrying | DeadLetter
    attempt_count    INTEGER      NOT NULL DEFAULT 0,
    max_attempts     INTEGER      NOT NULL DEFAULT 5,
    next_retry_at    TIMESTAMPTZ,
    http_status      INTEGER,
    last_error       TEXT,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_webhook_delivery PRIMARY KEY (id)
);

CREATE TABLE ntf.inbound_webhook_log (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    provider         VARCHAR(80)  NOT NULL,
    event_key        VARCHAR(150) NOT NULL,
    signature_valid  BOOLEAN      NOT NULL DEFAULT FALSE,
    payload          JSONB        NOT NULL,
    received_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_inbound_webhook_log PRIMARY KEY (id)
);

CREATE INDEX idx_ntf_msg_org_status    ON ntf.notification_message (organization_id, status);
CREATE INDEX idx_wh_delivery_status    ON ntf.webhook_delivery (organization_id, status, next_retry_at);
CREATE INDEX idx_wh_inbound_provider   ON ntf.inbound_webhook_log (organization_id, provider, received_at DESC);

ALTER TABLE ntf.notification_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE ntf.notification_message  ENABLE ROW LEVEL SECURITY;
ALTER TABLE ntf.webhook_endpoint      ENABLE ROW LEVEL SECURITY;
ALTER TABLE ntf.webhook_delivery      ENABLE ROW LEVEL SECURITY;
ALTER TABLE ntf.inbound_webhook_log   ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON ntf.notification_template USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON ntf.notification_message  USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON ntf.webhook_endpoint      USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON ntf.webhook_delivery      USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON ntf.inbound_webhook_log   USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON ntf.notification_template FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON ntf.notification_message  FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON ntf.webhook_endpoint      FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON ntf.webhook_delivery      FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON ntf.inbound_webhook_log   FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

CREATE TABLE ntf.outbox (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type   VARCHAR(100) NOT NULL,
    aggregate_id     UUID         NOT NULL,
    event_type       VARCHAR(150) NOT NULL,
    payload          JSONB        NOT NULL,
    organization_id  UUID         NOT NULL,
    correlation_id   UUID         NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    published_at     TIMESTAMPTZ,
    CONSTRAINT pk_outbox PRIMARY KEY (id)
);
CREATE INDEX idx_outbox_unpublished ON ntf.outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE ntf.processed_event (
    event_id      UUID         NOT NULL,
    event_type    VARCHAR(150) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT pk_processed_event PRIMARY KEY (event_id)
);
