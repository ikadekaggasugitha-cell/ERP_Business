-- name: CreateDocument :one
INSERT INTO dms.document_object (
    organization_id, document_no, title, category, mime_type, size_bytes,
    checksum_sha256, storage_bucket, storage_key, current_version, status, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, 1, 'Active', $10
)
RETURNING id, organization_id, document_no, title, category, mime_type, size_bytes,
          checksum_sha256, storage_bucket, storage_key, current_version, status, created_at, row_version;

-- name: GetDocument :one
SELECT id, organization_id, document_no, title, category, mime_type, size_bytes,
       checksum_sha256, storage_bucket, storage_key, current_version, status,
       created_at, created_by, updated_at, updated_by, row_version
FROM dms.document_object
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListDocuments :many
SELECT id, organization_id, document_no, title, category, mime_type, size_bytes,
       storage_bucket, storage_key, current_version, status, created_at, row_version
FROM dms.document_object
WHERE deleted_at IS NULL
  AND (sqlc.narg(category)::text IS NULL OR category = sqlc.narg(category))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountDocuments :one
SELECT count(*)::bigint
FROM dms.document_object
WHERE deleted_at IS NULL
  AND (sqlc.narg(category)::text IS NULL OR category = sqlc.narg(category));

-- name: BumpDocumentVersion :one
UPDATE dms.document_object
SET current_version = current_version + 1,
    storage_key = $3,
    mime_type = $4,
    size_bytes = $5,
    checksum_sha256 = $6,
    updated_by = $7
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING current_version, row_version;

-- name: ArchiveDocument :execrows
UPDATE dms.document_object
SET status = 'Archived', deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateDocumentVersion :one
INSERT INTO dms.document_version (
    organization_id, document_id, version_no, storage_key, mime_type, size_bytes,
    checksum_sha256, change_note, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, organization_id, document_id, version_no, storage_key, mime_type, size_bytes,
          checksum_sha256, change_note, created_at, row_version;

-- name: ListDocumentVersions :many
SELECT id, organization_id, document_id, version_no, storage_key, mime_type, size_bytes,
       checksum_sha256, change_note, created_at, row_version
FROM dms.document_version
WHERE document_id = $1 AND deleted_at IS NULL
ORDER BY version_no DESC;

-- name: CreateAttachmentLink :one
INSERT INTO dms.entity_attachment_link (
    organization_id, document_id, entity_type, entity_id, label, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, organization_id, document_id, entity_type, entity_id, label, created_at, row_version;

-- name: ListAttachmentLinks :many
SELECT id, organization_id, document_id, entity_type, entity_id, label, created_at, row_version
FROM dms.entity_attachment_link
WHERE deleted_at IS NULL
  AND (sqlc.narg(entity_type)::text IS NULL OR entity_type = sqlc.narg(entity_type))
  AND (sqlc.narg(entity_id)::uuid IS NULL OR entity_id = sqlc.narg(entity_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAttachmentLinks :one
SELECT count(*)::bigint
FROM dms.entity_attachment_link
WHERE deleted_at IS NULL
  AND (sqlc.narg(entity_type)::text IS NULL OR entity_type = sqlc.narg(entity_type))
  AND (sqlc.narg(entity_id)::uuid IS NULL OR entity_id = sqlc.narg(entity_id));

-- name: DeleteAttachmentLink :execrows
UPDATE dms.entity_attachment_link
SET deleted_at = now(), updated_by = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: InsertOutbox :exec
INSERT INTO dms.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM dms.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE dms.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;
