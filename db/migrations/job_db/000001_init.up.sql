-- =============================================================================
-- job_db — Application Jobs (SM36/SM37) & Number Range Management (SNRO)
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

CREATE SCHEMA IF NOT EXISTS job;

CREATE TABLE job.job_definition (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    code               VARCHAR(60)  NOT NULL,
    name               VARCHAR(200) NOT NULL,
    job_type           VARCHAR(60)  NOT NULL, -- MRP | Depreciation | FXReval | Dunning | PaymentRun | RAR | Generic
    description        TEXT         NOT NULL DEFAULT '',
    parameters_schema  JSONB        NOT NULL DEFAULT '{}'::jsonb,
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    deleted_at         TIMESTAMPTZ,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_job_definition PRIMARY KEY (id),
    CONSTRAINT uq_job_definition_code UNIQUE (organization_id, code),
    CONSTRAINT uq_job_definition_org_id UNIQUE (organization_id, id)
);

CREATE TABLE job.job_schedule (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    job_definition_id  UUID         NOT NULL,
    cron_expression    VARCHAR(100) NOT NULL,
    time_zone          VARCHAR(60)  NOT NULL DEFAULT 'UTC',
    next_run_at        TIMESTAMPTZ,
    last_run_at        TIMESTAMPTZ,
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_job_schedule PRIMARY KEY (id),
    CONSTRAINT uq_job_schedule_definition UNIQUE (organization_id, job_definition_id),
    CONSTRAINT fk_job_schedule_definition FOREIGN KEY (organization_id, job_definition_id)
        REFERENCES job.job_definition (organization_id, id)
);

CREATE TABLE job.job_run (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    job_definition_id  UUID         NOT NULL,
    run_no             VARCHAR(60)  NOT NULL,
    status             VARCHAR(20)  NOT NULL DEFAULT 'Scheduled', -- Scheduled | Running | Completed | Failed | Cancelled
    trigger_mode       VARCHAR(20)  NOT NULL DEFAULT 'Manual', -- Manual | Scheduled
    parameters         JSONB        NOT NULL DEFAULT '{}'::jsonb,
    result_summary     JSONB,
    error_message      TEXT,
    triggered_by       UUID,
    started_at         TIMESTAMPTZ,
    finished_at        TIMESTAMPTZ,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_job_run PRIMARY KEY (id),
    CONSTRAINT uq_job_run_no UNIQUE (organization_id, run_no),
    CONSTRAINT uq_job_run_org_id UNIQUE (organization_id, id),
    CONSTRAINT fk_job_run_definition FOREIGN KEY (organization_id, job_definition_id)
        REFERENCES job.job_definition (organization_id, id)
);

CREATE TABLE job.job_run_log (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    job_run_id         UUID         NOT NULL,
    level              VARCHAR(10)  NOT NULL DEFAULT 'INFO', -- INFO | WARN | ERROR
    message            TEXT         NOT NULL,
    logged_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    CONSTRAINT pk_job_run_log PRIMARY KEY (id),
    CONSTRAINT fk_job_run_log_run FOREIGN KEY (organization_id, job_run_id)
        REFERENCES job.job_run (organization_id, id)
);

CREATE TABLE job.number_range_object (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    object_code        VARCHAR(60)  NOT NULL,
    name               VARCHAR(200) NOT NULL,
    description        TEXT         NOT NULL DEFAULT '',
    prefix             VARCHAR(30)  NOT NULL DEFAULT '',
    suffix             VARCHAR(30)  NOT NULL DEFAULT '',
    padding            INTEGER      NOT NULL DEFAULT 6,
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    deleted_at         TIMESTAMPTZ,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_number_range_object PRIMARY KEY (id),
    CONSTRAINT uq_number_range_object_code UNIQUE (organization_id, object_code),
    CONSTRAINT uq_number_range_object_org_id UNIQUE (organization_id, id),
    CONSTRAINT ck_number_range_padding CHECK (padding >= 0 AND padding <= 20)
);

CREATE TABLE job.number_range_interval (
    id                 UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id    UUID         NOT NULL,
    object_id          UUID         NOT NULL,
    company_code       VARCHAR(20)  NOT NULL DEFAULT '',
    fiscal_year        INTEGER      NOT NULL DEFAULT 0,
    number_from        BIGINT       NOT NULL,
    number_to          BIGINT       NOT NULL,
    current_number     BIGINT       NOT NULL,
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by         UUID         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by         UUID,
    row_version        INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_number_range_interval PRIMARY KEY (id),
    CONSTRAINT uq_number_range_interval_key UNIQUE (organization_id, object_id, company_code, fiscal_year),
    CONSTRAINT fk_number_range_interval_object FOREIGN KEY (organization_id, object_id)
        REFERENCES job.number_range_object (organization_id, id),
    CONSTRAINT ck_number_range_bounds CHECK (number_from > 0 AND number_to >= number_from
        AND current_number >= number_from - 1 AND current_number <= number_to)
);

CREATE INDEX idx_job_definition_org_type ON job.job_definition (organization_id, job_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_job_schedule_next_run ON job.job_schedule (next_run_at) WHERE is_active;
CREATE INDEX idx_job_run_org_status ON job.job_run (organization_id, status, created_at DESC);
CREATE INDEX idx_job_run_definition ON job.job_run (organization_id, job_definition_id, created_at DESC);
CREATE INDEX idx_job_run_log_run ON job.job_run_log (organization_id, job_run_id, logged_at DESC);
CREATE INDEX idx_number_range_interval_object ON job.number_range_interval (organization_id, object_id, fiscal_year, company_code);

ALTER TABLE job.job_definition        ENABLE ROW LEVEL SECURITY;
ALTER TABLE job.job_schedule          ENABLE ROW LEVEL SECURITY;
ALTER TABLE job.job_run               ENABLE ROW LEVEL SECURITY;
ALTER TABLE job.job_run_log           ENABLE ROW LEVEL SECURITY;
ALTER TABLE job.number_range_object   ENABLE ROW LEVEL SECURITY;
ALTER TABLE job.number_range_interval ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON job.job_definition        USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON job.job_schedule          USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON job.job_run               USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON job.job_run_log           USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON job.number_range_object   USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));
CREATE POLICY scope_isolation ON job.number_range_interval USING (organization_id = ANY (public.current_org_scope())) WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON job.job_definition        FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON job.job_schedule          FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON job.job_run               FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON job.number_range_object   FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON job.number_range_interval FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();

CREATE TABLE job.outbox (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type   VARCHAR(100) NOT NULL,
    aggregate_id     UUID         NOT NULL,
    event_type       VARCHAR(150) NOT NULL,
    payload          JSONB        NOT NULL,
    organization_id  UUID         NOT NULL,
    correlation_id   UUID         NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    published_at     TIMESTAMPTZ,
    CONSTRAINT pk_job_outbox PRIMARY KEY (id)
);
CREATE INDEX idx_job_outbox_unpublished ON job.outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE job.processed_event (
    event_id      UUID         NOT NULL,
    event_type    VARCHAR(150) NOT NULL,
    processed_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT pk_job_processed_event PRIMARY KEY (event_id)
);
