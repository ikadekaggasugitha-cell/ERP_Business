-- name: CreatePartyRole :one
INSERT INTO md.party_role (
    organization_id, party_id, role_code, created_by
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, row_version;

-- name: ListPartyRoles :many
SELECT id, organization_id, party_id, role_code, row_version
FROM md.party_role
WHERE party_id = $1 AND deleted_at IS NULL
ORDER BY role_code;

-- name: GetPartyRole :one
SELECT id, organization_id, party_id, role_code, row_version
FROM md.party_role
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeletePartyRole :execrows
UPDATE md.party_role
SET deleted_at = now(), updated_by = $4
WHERE id = $1 AND party_id = $2 AND row_version = $3 AND deleted_at IS NULL;

-- name: ClearDefaultPartnerFunction :exec
UPDATE md.partner_function
SET is_default = false, updated_by = $4
WHERE organization_id = $1 AND party_id = $2 AND function_code = $3
  AND is_default = true AND deleted_at IS NULL;

-- name: CreatePartnerFunction :one
INSERT INTO md.partner_function (
    organization_id, party_id, function_code, partner_id, is_default, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, row_version;

-- name: ListPartnerFunctions :many
SELECT pf.id, pf.organization_id, pf.party_id, pf.function_code, pf.partner_id,
       p.code AS partner_code, p.name AS partner_name, p.party_type AS partner_party_type,
       pf.is_default, pf.row_version
FROM md.partner_function pf
JOIN md.party p ON p.id = pf.partner_id
WHERE pf.party_id = $1 AND pf.deleted_at IS NULL
  AND (sqlc.narg(function_code)::text IS NULL OR pf.function_code = sqlc.narg(function_code)::text)
ORDER BY pf.function_code, pf.is_default DESC, p.code;

-- name: GetPartnerFunction :one
SELECT id, organization_id, party_id, function_code, partner_id, is_default, row_version
FROM md.partner_function
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeletePartnerFunction :execrows
UPDATE md.partner_function
SET deleted_at = now(), updated_by = $4
WHERE id = $1 AND party_id = $2 AND row_version = $3 AND deleted_at IS NULL;
