-- maintenance_db — Gelombang 3 Fase 3C: Maintenance Notifications (EAM/PM)

CREATE TABLE IF NOT EXISTS mnt.notification (
    id                      uuid        NOT NULL DEFAULT gen_random_uuid(),
    organization_id         uuid        NOT NULL,
    notif_no                varchar(50) NOT NULL,
    asset_ref               uuid        NOT NULL,
    functional_location_ref uuid,
    priority                varchar(20) NOT NULL DEFAULT 'Medium' CHECK (priority IN ('Low', 'Medium', 'High', 'Critical')),
    symptom                 text        NOT NULL,
    reported_by             uuid        NOT NULL,
    status                  varchar(20) NOT NULL DEFAULT 'Reported' CHECK (status IN ('Reported', 'Converted', 'Closed')),
    work_order_id           uuid        REFERENCES mnt.work_order (id),
    created_at              timestamptz NOT NULL DEFAULT now(),
    created_by              uuid        NOT NULL,
    updated_at              timestamptz NOT NULL DEFAULT now(),
    updated_by              uuid,
    deleted_at              timestamptz,
    row_version             integer     NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    CONSTRAINT uq_mnt_notification_no UNIQUE (organization_id, notif_no)
);

CREATE INDEX IF NOT EXISTS idx_mnt_notif_org_status ON mnt.notification (organization_id, status) WHERE deleted_at IS NULL;

ALTER TABLE mnt.notification ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS scope_isolation ON mnt.notification;
CREATE POLICY scope_isolation ON mnt.notification
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

DROP TRIGGER IF EXISTS touch_row ON mnt.notification;
CREATE TRIGGER touch_row BEFORE UPDATE ON mnt.notification FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
