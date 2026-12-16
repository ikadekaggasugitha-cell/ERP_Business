-- name: CreateFunctionalUnit :one
INSERT INTO org.functional_unit (
    organization_id, unit_type, code, name, organization_ref_id, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, row_version;

-- name: ListFunctionalUnits :many
SELECT id, organization_id, unit_type, code, name, organization_ref_id, is_active, row_version
FROM org.functional_unit
WHERE deleted_at IS NULL
  AND (sqlc.narg(unit_type)::text IS NULL OR unit_type = sqlc.narg(unit_type)::text)
  AND (sqlc.narg(organization_ref_id)::uuid IS NULL OR organization_ref_id = sqlc.narg(organization_ref_id)::uuid)
ORDER BY unit_type, code
LIMIT $1 OFFSET $2;

-- name: CountFunctionalUnits :one
SELECT count(*)::bigint
FROM org.functional_unit
WHERE deleted_at IS NULL
  AND (sqlc.narg(unit_type)::text IS NULL OR unit_type = sqlc.narg(unit_type)::text)
  AND (sqlc.narg(organization_ref_id)::uuid IS NULL OR organization_ref_id = sqlc.narg(organization_ref_id)::uuid);

-- name: GetFunctionalUnit :one
SELECT id, organization_id, unit_type, code, name, organization_ref_id, is_active, row_version
FROM org.functional_unit
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateFunctionalUnit :one
UPDATE org.functional_unit
SET name = $3,
    organization_ref_id = $4,
    is_active = $5,
    updated_by = $6
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING id, organization_id, unit_type, code, name, organization_ref_id, is_active, row_version;

-- name: DeleteFunctionalUnit :execrows
UPDATE org.functional_unit
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CountActiveFunctionalAssignmentsForUnit :one
SELECT count(*)::bigint
FROM org.functional_assignment
WHERE deleted_at IS NULL
  AND (source_unit_id = $1 OR target_unit_id = $1);

-- name: CreateFunctionalAssignment :one
INSERT INTO org.functional_assignment (
    organization_id, assignment_type, source_unit_id, target_unit_id, created_by
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING id, row_version;

-- name: ListFunctionalAssignments :many
SELECT a.id, a.organization_id, a.assignment_type, a.row_version,
       a.source_unit_id, su.code::text AS source_code, su.name::text AS source_name,
       su.unit_type::text AS source_unit_type,
       a.target_unit_id, tu.code::text AS target_code, tu.name::text AS target_name,
       tu.unit_type::text AS target_unit_type
FROM org.functional_assignment a
JOIN org.functional_unit su ON su.id = a.source_unit_id
JOIN org.functional_unit tu ON tu.id = a.target_unit_id
WHERE a.deleted_at IS NULL
  AND (sqlc.narg(assignment_type)::text IS NULL OR a.assignment_type = sqlc.narg(assignment_type)::text)
  AND (sqlc.narg(source_unit_id)::uuid IS NULL OR a.source_unit_id = sqlc.narg(source_unit_id)::uuid)
  AND (sqlc.narg(target_unit_id)::uuid IS NULL OR a.target_unit_id = sqlc.narg(target_unit_id)::uuid)
ORDER BY a.assignment_type, su.code, tu.code
LIMIT $1 OFFSET $2;

-- name: CountFunctionalAssignments :one
SELECT count(*)::bigint
FROM org.functional_assignment a
WHERE a.deleted_at IS NULL
  AND (sqlc.narg(assignment_type)::text IS NULL OR a.assignment_type = sqlc.narg(assignment_type)::text)
  AND (sqlc.narg(source_unit_id)::uuid IS NULL OR a.source_unit_id = sqlc.narg(source_unit_id)::uuid)
  AND (sqlc.narg(target_unit_id)::uuid IS NULL OR a.target_unit_id = sqlc.narg(target_unit_id)::uuid);

-- name: DeleteFunctionalAssignment :execrows
UPDATE org.functional_assignment
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;
-- name: GetFunctionalAssignment :one
SELECT id, organization_id, assignment_type, source_unit_id, target_unit_id, row_version
FROM org.functional_assignment
WHERE id = $1 AND deleted_at IS NULL;
