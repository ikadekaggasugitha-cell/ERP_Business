-- ---- projects ---------------------------------------------------------------

-- name: CreateProject :one
INSERT INTO mig.migration_project (
    organization_id, code, name, description, source_type, status, metadata, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetProject :one
SELECT * FROM mig.migration_project
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListProjects :many
SELECT * FROM mig.migration_project
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountProjects :one
SELECT count(*)::bigint
FROM mig.migration_project
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: UpdateProject :one
UPDATE mig.migration_project
SET code = $3,
    name = $4,
    description = $5,
    source_type = $6,
    status = $7,
    metadata = $8,
    updated_by = $9
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteProject :execrows
UPDATE mig.migration_project
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- ---- object mappings ---------------------------------------------------------

-- name: CreateMapping :one
INSERT INTO mig.migration_object_mapping (
    organization_id, project_id, object_type, source_object, target_object,
    mapping_config, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetMapping :one
SELECT * FROM mig.migration_object_mapping
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListMappings :many
SELECT * FROM mig.migration_object_mapping
WHERE deleted_at IS NULL
  AND (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id))
  AND (sqlc.narg(object_type)::text IS NULL OR object_type = sqlc.narg(object_type))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountMappings :one
SELECT count(*)::bigint
FROM mig.migration_object_mapping
WHERE deleted_at IS NULL
  AND (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id))
  AND (sqlc.narg(object_type)::text IS NULL OR object_type = sqlc.narg(object_type));

-- name: UpdateMapping :one
UPDATE mig.migration_object_mapping
SET object_type = $3,
    source_object = $4,
    target_object = $5,
    mapping_config = $6,
    is_active = $7,
    updated_by = $8
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteMapping :execrows
UPDATE mig.migration_object_mapping
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- ---- staging batches ---------------------------------------------------------

-- name: CreateBatch :one
INSERT INTO mig.staging_batch (
    organization_id, project_id, mapping_id, batch_no, status, source_format, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetBatch :one
SELECT * FROM mig.staging_batch
WHERE id = $1;

-- name: GetBatchForUpdate :one
SELECT * FROM mig.staging_batch
WHERE id = $1
FOR UPDATE;

-- name: ListBatches :many
SELECT * FROM mig.staging_batch
WHERE (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountBatches :one
SELECT count(*)::bigint
FROM mig.staging_batch
WHERE (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: MarkBatchUploaded :one
UPDATE mig.staging_batch
SET status = 'Uploaded',
    source_format = $3,
    row_count = $4,
    valid_count = 0,
    error_count = 0,
    warning_count = 0,
    summary = '{}'::jsonb,
    uploaded_at = now(),
    validated_at = NULL,
    simulated_at = NULL,
    updated_by = $5
WHERE id = $1 AND row_version = $2
RETURNING *;

-- name: MarkBatchValidated :one
UPDATE mig.staging_batch
SET status = 'Validated',
    row_count = $3,
    valid_count = $4,
    error_count = $5,
    warning_count = $6,
    summary = $7,
    validated_at = now(),
    updated_by = $8
WHERE id = $1 AND row_version = $2
RETURNING *;

-- name: MarkBatchSimulated :one
UPDATE mig.staging_batch
SET status = 'Simulated',
    summary = $3,
    simulated_at = now(),
    updated_by = $4
WHERE id = $1 AND row_version = $2
RETURNING *;

-- name: MarkBatchExecuted :one
UPDATE mig.staging_batch
SET status = 'Executed',
    summary = $3,
    executed_at = now(),
    updated_by = $4
WHERE id = $1 AND row_version = $2
RETURNING *;

-- ---- staging rows & errors ---------------------------------------------------

-- name: InsertStagingRow :one
INSERT INTO mig.staging_row (
    organization_id, batch_id, row_no, raw_data, created_by
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: DeleteRowsByBatch :exec
DELETE FROM mig.staging_row WHERE batch_id = $1;

-- name: DeleteErrorsByBatch :exec
DELETE FROM mig.staging_error WHERE batch_id = $1;

-- name: ListAllRowsByBatch :many
SELECT * FROM mig.staging_row
WHERE batch_id = $1
ORDER BY row_no;

-- name: UpdateRowValidation :exec
UPDATE mig.staging_row
SET status = $2, normalized_data = $3, error_count = $4
WHERE id = $1;

-- name: MarkRowsStatus :exec
UPDATE mig.staging_row
SET status = $3
WHERE batch_id = $1 AND status = $2;

-- name: InsertStagingError :one
INSERT INTO mig.staging_error (
    organization_id, batch_id, row_id, row_no, field, code, message, severity, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: ListErrorsByBatch :many
SELECT * FROM mig.staging_error
WHERE batch_id = $1
  AND (sqlc.narg(severity)::text IS NULL OR severity = sqlc.narg(severity))
ORDER BY row_no, created_at
LIMIT $2 OFFSET $3;

-- name: CountErrorsByBatch :one
SELECT count(*)::bigint
FROM mig.staging_error
WHERE batch_id = $1
  AND (sqlc.narg(severity)::text IS NULL OR severity = sqlc.narg(severity));

-- ---- outbox & inbox ----------------------------------------------------------

-- name: InsertOutbox :exec
INSERT INTO mig.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM mig.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE mig.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: MarkEventProcessed :execrows
INSERT INTO mig.processed_event (event_id, event_type)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;
