-- name: CreateParty :one
INSERT INTO md.party (
    organization_id, code, name, party_type, tax_id, is_shared,
    credit_limit, payment_terms_days, currency_code, is_credit_blocked, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, row_version;

-- name: GetParty :one
SELECT id, organization_id, code, name, party_type, tax_id, is_shared,
       credit_limit, payment_terms_days, currency_code, is_credit_blocked,
       created_at, created_by, updated_at, updated_by, deleted_at, row_version
FROM md.party
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListParties :many
SELECT id, organization_id, code, name, party_type, tax_id, is_shared,
       credit_limit, payment_terms_days, currency_code, is_credit_blocked, row_version
FROM md.party
WHERE deleted_at IS NULL
  AND (sqlc.narg(party_type)::text IS NULL OR party_type = sqlc.narg(party_type)::text)
ORDER BY code
LIMIT $1 OFFSET $2;

-- name: CountParties :one
SELECT count(*)::bigint
FROM md.party
WHERE deleted_at IS NULL
  AND (sqlc.narg(party_type)::text IS NULL OR party_type = sqlc.narg(party_type)::text);

-- name: UpdateParty :one
UPDATE md.party
SET name = $3, party_type = $4, tax_id = $5, is_shared = $6,
    credit_limit = $7, payment_terms_days = $8, currency_code = $9, is_credit_blocked = $10,
    updated_by = $11
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND organization_id <> '00000000-0000-0000-0000-000000000000'::uuid
RETURNING row_version;

-- name: DeleteParty :execrows
UPDATE md.party
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND organization_id <> '00000000-0000-0000-0000-000000000000'::uuid;

-- name: CreatePartyAddress :one
INSERT INTO md.party_address (
    organization_id, party_id, address_type, line1, line2, city,
    state_province, postal_code, country_code, is_primary, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, row_version;

-- name: ListPartyAddresses :many
SELECT id, party_id, address_type, line1, line2, city, state_province, postal_code, country_code, is_primary, row_version
FROM md.party_address
WHERE party_id = $1 AND deleted_at IS NULL
ORDER BY is_primary DESC, created_at;

-- name: CreateItem :one
INSERT INTO md.item (
    organization_id, code, name, item_type, base_uom,
    default_vendor_id, lead_time_days, reorder_point, safety_stock,
    valuation_method, standard_cost, inventory_account_id, cogs_account_id,
    default_sales_price, sales_account_id, created_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, $13,
    $14, $15, $16
)
RETURNING id, row_version;

-- name: GetItem :one
SELECT id, organization_id, code, name, item_type, base_uom,
       default_vendor_id, lead_time_days, reorder_point, safety_stock,
       valuation_method, standard_cost, inventory_account_id, cogs_account_id,
       default_sales_price, sales_account_id,
       created_at, created_by, updated_at, updated_by, deleted_at, row_version
FROM md.item
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListItems :many
SELECT id, organization_id, code, name, item_type, base_uom,
       default_vendor_id, lead_time_days, reorder_point, safety_stock,
       valuation_method, standard_cost, inventory_account_id, cogs_account_id,
       default_sales_price, sales_account_id, row_version
FROM md.item
WHERE deleted_at IS NULL
  AND (sqlc.narg(item_type)::text IS NULL OR item_type = sqlc.narg(item_type)::text)
ORDER BY code
LIMIT $1 OFFSET $2;

-- name: CountItems :one
SELECT count(*)::bigint
FROM md.item
WHERE deleted_at IS NULL
  AND (sqlc.narg(item_type)::text IS NULL OR item_type = sqlc.narg(item_type)::text);

-- name: UpdateItem :one
UPDATE md.item
SET name = $3, item_type = $4, base_uom = $5,
    default_vendor_id = $6, lead_time_days = $7, reorder_point = $8, safety_stock = $9,
    valuation_method = $10, standard_cost = $11, inventory_account_id = $12, cogs_account_id = $13,
    default_sales_price = $14, sales_account_id = $15, updated_by = $16
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND organization_id <> '00000000-0000-0000-0000-000000000000'::uuid
RETURNING row_version;

-- name: DeleteItem :execrows
UPDATE md.item
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
  AND organization_id <> '00000000-0000-0000-0000-000000000000'::uuid;

-- name: CreateItemUOM :exec
INSERT INTO md.item_uom (
    organization_id, item_id, uom_code, conversion_to_base, is_base, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6
);

-- name: ListItemUOMs :many
SELECT id, item_id, uom_code, conversion_to_base, is_base, row_version
FROM md.item_uom
WHERE item_id = $1 AND deleted_at IS NULL
ORDER BY is_base DESC, uom_code;

-- name: InsertOutbox :exec
INSERT INTO md.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM md.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE md.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;
