-- Measuring points & counters.

-- name: CreateMeasuringPoint :one
INSERT INTO mnt.measuring_point (
    organization_id, code, name, asset_ref, point_type, unit, status, description, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, code, name, asset_ref, point_type, unit, current_value, status, description, row_version;

-- name: GetMeasuringPoint :one
SELECT id, organization_id, code, name, asset_ref, point_type, unit, current_value,
       status, description, row_version
FROM mnt.measuring_point
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetMeasuringPointForUpdate :one
SELECT id, organization_id, code, name, asset_ref, point_type, unit, current_value,
       status, description, row_version
FROM mnt.measuring_point
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;

-- name: ListMeasuringPoints :many
SELECT id, organization_id, code, name, asset_ref, point_type, unit, current_value,
       status, description, row_version
FROM mnt.measuring_point
WHERE deleted_at IS NULL
  AND (sqlc.narg('asset_ref')::uuid IS NULL OR asset_ref = sqlc.narg('asset_ref'))
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
ORDER BY code
LIMIT $1 OFFSET $2;

-- name: CountMeasuringPoints :one
SELECT count(*)
FROM mnt.measuring_point
WHERE deleted_at IS NULL
  AND (sqlc.narg('asset_ref')::uuid IS NULL OR asset_ref = sqlc.narg('asset_ref'))
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'));

-- name: UpdateMeasuringPointValue :one
UPDATE mnt.measuring_point
SET current_value = $2, updated_by = $3
WHERE id = $1 AND row_version = $4 AND deleted_at IS NULL
RETURNING row_version;

-- name: CreateMeasurementReading :one
INSERT INTO mnt.measurement_reading (
    organization_id, measuring_point_id, reading_value, delta_value,
    reading_at, recorded_by, notes, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, reading_value, delta_value, reading_at, row_version;

-- name: ListMeasurementReadings :many
SELECT id, organization_id, measuring_point_id, reading_value, delta_value,
       reading_at, recorded_by, notes, row_version
FROM mnt.measurement_reading
WHERE measuring_point_id = $1 AND deleted_at IS NULL
ORDER BY reading_at DESC, created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountMeasurementReadings :one
SELECT count(*)
FROM mnt.measurement_reading
WHERE measuring_point_id = $1 AND deleted_at IS NULL;
