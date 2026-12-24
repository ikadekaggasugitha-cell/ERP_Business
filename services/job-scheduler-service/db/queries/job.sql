-- sqlc queries for job-scheduler-service (job definitions, schedules, runs,
-- logs, number ranges, outbox, processed_event).

-- ---- job definitions ---------------------------------------------------

-- name: CreateDefinition :one
INSERT INTO job.job_definition (
    organization_id, code, name, job_type, description, parameters_schema,
    is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetDefinition :one
SELECT * FROM job.job_definition
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListDefinitions :many
SELECT * FROM job.job_definition
WHERE deleted_at IS NULL
  AND (sqlc.narg(job_type)::text IS NULL OR job_type = sqlc.narg(job_type))
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountDefinitions :one
SELECT count(*)::bigint
FROM job.job_definition
WHERE deleted_at IS NULL
  AND (sqlc.narg(job_type)::text IS NULL OR job_type = sqlc.narg(job_type))
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active));

-- name: UpdateDefinition :one
UPDATE job.job_definition
SET code = $3,
    name = $4,
    job_type = $5,
    description = $6,
    parameters_schema = $7,
    is_active = $8,
    updated_by = $9
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteDefinition :execrows
UPDATE job.job_definition
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- ---- schedules ----------------------------------------------------------

-- name: GetScheduleByDefinition :one
SELECT * FROM job.job_schedule
WHERE job_definition_id = $1;

-- name: ListSchedulesByOrganization :many
SELECT * FROM job.job_schedule;

-- name: UpsertSchedule :one
INSERT INTO job.job_schedule (
    organization_id, job_definition_id, cron_expression, time_zone,
    next_run_at, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (organization_id, job_definition_id) DO UPDATE
SET cron_expression = EXCLUDED.cron_expression,
    time_zone = EXCLUDED.time_zone,
    next_run_at = EXCLUDED.next_run_at,
    is_active = EXCLUDED.is_active,
    updated_by = EXCLUDED.created_by
RETURNING *;

-- name: DeactivateSchedulesByDefinition :exec
UPDATE job.job_schedule
SET is_active = FALSE, updated_by = $2
WHERE job_definition_id = $1 AND is_active;

-- ---- job runs -----------------------------------------------------------

-- name: CreateRun :one
INSERT INTO job.job_run (
    organization_id, job_definition_id, run_no, status, trigger_mode,
    parameters, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetRun :one
SELECT * FROM job.job_run
WHERE id = $1;

-- name: ListRuns :many
SELECT * FROM job.job_run
WHERE (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(job_definition_id)::uuid IS NULL OR job_definition_id = sqlc.narg(job_definition_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountRuns :one
SELECT count(*)::bigint
FROM job.job_run
WHERE (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(job_definition_id)::uuid IS NULL OR job_definition_id = sqlc.narg(job_definition_id));

-- name: MarkRunRunning :one
UPDATE job.job_run
SET status = 'Running',
    started_at = now(),
    triggered_by = $3,
    updated_by = $3
WHERE id = $1 AND row_version = $2 AND status = 'Scheduled'
RETURNING *;

-- name: MarkRunCompleted :one
UPDATE job.job_run
SET status = 'Completed',
    result_summary = $3,
    finished_at = now(),
    updated_by = $4
WHERE id = $1 AND row_version = $2 AND status = 'Running'
RETURNING *;

-- name: MarkRunFailed :one
UPDATE job.job_run
SET status = 'Failed',
    error_message = $3,
    finished_at = now(),
    updated_by = $4
WHERE id = $1 AND row_version = $2 AND status = 'Running'
RETURNING *;

-- name: CancelRun :one
UPDATE job.job_run
SET status = 'Cancelled',
    error_message = COALESCE(sqlc.narg(error_message)::text, error_message),
    finished_at = now(),
    updated_by = $3
WHERE id = $1 AND row_version = $2 AND status IN ('Scheduled', 'Running')
RETURNING *;

-- name: CreateRunLog :one
INSERT INTO job.job_run_log (
    organization_id, job_run_id, level, message, created_by
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListRunLogs :many
SELECT * FROM job.job_run_log
WHERE job_run_id = $1
ORDER BY logged_at DESC, id
LIMIT $2 OFFSET $3;

-- ---- number ranges ------------------------------------------------------

-- name: CreateNumberRangeObject :one
INSERT INTO job.number_range_object (
    organization_id, object_code, name, description, prefix, suffix, padding,
    is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetNumberRangeObject :one
SELECT * FROM job.number_range_object
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListNumberRangeObjects :many
SELECT * FROM job.number_range_object
WHERE deleted_at IS NULL
ORDER BY object_code
LIMIT $1 OFFSET $2;

-- name: CountNumberRangeObjects :one
SELECT count(*)::bigint
FROM job.number_range_object
WHERE deleted_at IS NULL;

-- name: UpdateNumberRangeObject :one
UPDATE job.number_range_object
SET object_code = $3,
    name = $4,
    description = $5,
    prefix = $6,
    suffix = $7,
    padding = $8,
    is_active = $9,
    updated_by = $10
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteNumberRangeObject :execrows
UPDATE job.number_range_object
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateNumberRangeInterval :one
INSERT INTO job.number_range_interval (
    organization_id, object_id, company_code, fiscal_year, number_from,
    number_to, current_number, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: ListIntervalsByObject :many
SELECT * FROM job.number_range_interval
WHERE object_id = $1
ORDER BY fiscal_year, company_code
LIMIT $2 OFFSET $3;

-- name: ListAllIntervals :many
SELECT * FROM job.number_range_interval
ORDER BY object_id, fiscal_year, company_code;

-- name: GetIntervalByKey :one
SELECT * FROM job.number_range_interval
WHERE object_id = $1 AND company_code = $2 AND fiscal_year = $3 AND is_active = TRUE;

-- name: AllocateNextNumber :one
UPDATE job.number_range_interval
SET current_number = current_number + 1, updated_by = $4
WHERE object_id = $1
  AND company_code = $2
  AND fiscal_year = $3
  AND is_active = TRUE
  AND current_number < number_to
RETURNING *;

-- ---- outbox & inbox ----------------------------------------------------

-- name: InsertOutbox :exec
INSERT INTO job.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM job.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE job.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: MarkEventProcessed :execrows
INSERT INTO job.processed_event (event_id, event_type)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;
