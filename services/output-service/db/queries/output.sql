-- sqlc queries for output-service (templates, determination rules, jobs,
-- dispatch logs, outbox, processed_event).

-- ---- output templates --------------------------------------------------

-- name: CreateTemplate :one
INSERT INTO out.output_template (
    organization_id, code, name, document_type, output_format, channel,
    title_template, body_template, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetTemplate :one
SELECT * FROM out.output_template
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListTemplates :many
SELECT * FROM out.output_template
WHERE deleted_at IS NULL
  AND (sqlc.narg(document_type)::text IS NULL OR document_type = sqlc.narg(document_type))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountTemplates :one
SELECT count(*)::bigint
FROM out.output_template
WHERE deleted_at IS NULL
  AND (sqlc.narg(document_type)::text IS NULL OR document_type = sqlc.narg(document_type));

-- name: UpdateTemplate :one
UPDATE out.output_template
SET code = $3,
    name = $4,
    document_type = $5,
    output_format = $6,
    channel = $7,
    title_template = $8,
    body_template = $9,
    is_active = $10,
    updated_by = $11
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteTemplate :execrows
UPDATE out.output_template
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- ---- determination rules ----------------------------------------------

-- name: CreateRule :one
INSERT INTO out.determination_rule (
    organization_id, document_type, condition_field, condition_value,
    template_id, channel, priority, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetRule :one
SELECT * FROM out.determination_rule
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListRules :many
SELECT * FROM out.determination_rule
WHERE deleted_at IS NULL
  AND (sqlc.narg(document_type)::text IS NULL OR document_type = sqlc.narg(document_type))
ORDER BY document_type, priority ASC, created_at
LIMIT $1 OFFSET $2;

-- name: CountRules :one
SELECT count(*)::bigint
FROM out.determination_rule
WHERE deleted_at IS NULL
  AND (sqlc.narg(document_type)::text IS NULL OR document_type = sqlc.narg(document_type));

-- name: UpdateRule :one
UPDATE out.determination_rule
SET document_type = $3,
    condition_field = $4,
    condition_value = $5,
    template_id = $6,
    channel = $7,
    priority = $8,
    is_active = $9,
    updated_by = $10
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteRule :execrows
UPDATE out.determination_rule
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: ListActiveRulesForDocType :many
SELECT * FROM out.determination_rule
WHERE document_type = $1 AND deleted_at IS NULL AND is_active = TRUE
ORDER BY priority ASC, created_at ASC;

-- ---- output jobs -------------------------------------------------------

-- name: CreateJob :one
INSERT INTO out.output_job (
    organization_id, job_no, document_type, entity_id, source_event_id,
    template_id, channel, recipient, status, payload, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING *;

-- name: GetJob :one
SELECT * FROM out.output_job
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListJobs :many
SELECT * FROM out.output_job
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(document_type)::text IS NULL OR document_type = sqlc.narg(document_type))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountJobs :one
SELECT count(*)::bigint
FROM out.output_job
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(document_type)::text IS NULL OR document_type = sqlc.narg(document_type));

-- name: MarkJobRendered :one
UPDATE out.output_job
SET status = 'Rendered',
    output_document_id = $3,
    file_name = $4,
    storage_key = $5,
    mime_type = $6,
    size_bytes = $7,
    checksum_sha256 = $8,
    error_message = NULL,
    updated_by = $9
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND status IN ('Pending', 'Failed')
RETURNING *;

-- name: MarkJobFailed :execrows
UPDATE out.output_job
SET status = 'Failed', error_message = $3, updated_by = $4
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND status IN ('Pending', 'Failed', 'Rendered');

-- name: MarkJobDispatched :one
UPDATE out.output_job
SET status = 'Dispatched',
    channel = $3,
    recipient = $4,
    updated_by = $5
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND status IN ('Rendered', 'Dispatched')
RETURNING *;

-- name: MarkJobReprinted :one
UPDATE out.output_job
SET reprint_count = reprint_count + 1, updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND status IN ('Rendered', 'Dispatched')
RETURNING *;

-- ---- dispatch logs -----------------------------------------------------

-- name: CreateDispatchLog :one
INSERT INTO out.output_dispatch_log (
    organization_id, job_id, action, channel, recipient, status, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: ListDispatchLogs :many
SELECT * FROM out.output_dispatch_log
WHERE job_id = $1
ORDER BY attempted_at DESC
LIMIT $2 OFFSET $3;

-- ---- outbox & inbox ----------------------------------------------------

-- name: InsertOutbox :exec
INSERT INTO out.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM out.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE out.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: MarkEventProcessed :execrows
INSERT INTO out.processed_event (event_id, event_type)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;
