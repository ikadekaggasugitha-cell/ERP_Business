-- =============================================================================
-- hr_db 000004: Persist hr.leave_request and hr.attendance_log (RLS + triggers)
-- =============================================================================

CREATE TABLE hr.leave_request (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    employee_id      UUID         NOT NULL,
    leave_type       VARCHAR(30)  NOT NULL,
    start_date       DATE         NOT NULL,
    end_date         DATE         NOT NULL,
    days_count       INTEGER      NOT NULL,
    reason           TEXT,
    status           VARCHAR(20)  NOT NULL DEFAULT 'Pending',
    approved_by      UUID,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_leave_request PRIMARY KEY (id),
    CONSTRAINT fk_leave_request_employee
        FOREIGN KEY (employee_id) REFERENCES hr.employee (id) ON DELETE CASCADE,
    CONSTRAINT ck_leave_type
        CHECK (leave_type IN ('Annual','Sick','Maternity','Unpaid','Personal')),
    CONSTRAINT ck_leave_status
        CHECK (status IN ('Pending','Approved','Rejected')),
    CONSTRAINT ck_leave_date_range
        CHECK (end_date >= start_date AND days_count > 0)
);

CREATE TABLE hr.attendance_log (
    id               UUID         NOT NULL DEFAULT gen_random_uuid(),
    organization_id  UUID         NOT NULL,
    employee_id      UUID         NOT NULL,
    log_date         DATE         NOT NULL,
    status           VARCHAR(20)  NOT NULL,
    clock_in         VARCHAR(20),
    clock_out        VARCHAR(20),
    notes            TEXT,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by       UUID         NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by       UUID,
    deleted_at       TIMESTAMPTZ,
    row_version      INTEGER      NOT NULL DEFAULT 1,
    CONSTRAINT pk_attendance_log PRIMARY KEY (id),
    CONSTRAINT fk_attendance_log_employee
        FOREIGN KEY (employee_id) REFERENCES hr.employee (id) ON DELETE CASCADE,
    CONSTRAINT ck_attendance_status
        CHECK (status IN ('Present','Late','Absent','Leave','Remote'))
);

CREATE INDEX idx_leave_request_emp_status ON hr.leave_request (organization_id, employee_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_attendance_log_emp_date  ON hr.attendance_log (organization_id, log_date, employee_id) WHERE deleted_at IS NULL;

ALTER TABLE hr.leave_request  ENABLE ROW LEVEL SECURITY;
ALTER TABLE hr.attendance_log ENABLE ROW LEVEL SECURITY;

CREATE POLICY scope_isolation ON hr.leave_request
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE POLICY scope_isolation ON hr.attendance_log
    USING (organization_id = ANY (public.current_org_scope()))
    WITH CHECK (organization_id = ANY (public.current_org_scope()));

CREATE TRIGGER touch_row BEFORE UPDATE ON hr.leave_request  FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
CREATE TRIGGER touch_row BEFORE UPDATE ON hr.attendance_log FOR EACH ROW EXECUTE FUNCTION public.tg_touch_row();
