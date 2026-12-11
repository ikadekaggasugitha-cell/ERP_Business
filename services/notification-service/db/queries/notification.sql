-- name: CreateTemplate :one
INSERT INTO ntf.notification_template (
    organization_id, code, channel, subject_template, body_template, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, organization_id, code, channel, subject_template, body_template, is_active, row_version;

-- name: GetTemplateByCodeChannel :one
SELECT id, organization_id, code, channel, subject_template, body_template, is_active, row_version
FROM ntf.notification_template
WHERE code = $1 AND channel = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: ListTemplates :many
SELECT id, organization_id, code, channel, subject_template, body_template, is_active, row_version
FROM ntf.notification_template
WHERE deleted_at IS NULL
ORDER BY code, channel
LIMIT $1 OFFSET $2;

-- name: CountTemplates :one
SELECT count(*)::bigint
FROM ntf.notification_template
WHERE deleted_at IS NULL;

-- name: CreateMessage :one
INSERT INTO ntf.notification_message (
    organization_id, template_code, channel, recipient, subject, body,
    status, attempt_count, last_error, sent_at, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, organization_id, template_code, channel, recipient, subject, status, attempt_count, sent_at, created_at, row_version;

-- name: ListMessages :many
SELECT id, organization_id, template_code, channel, recipient, subject, status, attempt_count, last_error, sent_at, created_at, row_version
FROM ntf.notification_message
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountMessages :one
SELECT count(*)::bigint
FROM ntf.notification_message
WHERE deleted_at IS NULL;

-- name: CreateWebhookEndpoint :one
INSERT INTO ntf.webhook_endpoint (
    organization_id, name, target_url, event_types, signing_secret, is_active, timeout_ms, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING id, organization_id, name, target_url, event_types, is_active, timeout_ms, row_version;

-- name: GetWebhookEndpoint :one
SELECT id, organization_id, name, target_url, event_types, signing_secret, is_active, timeout_ms, row_version
FROM ntf.webhook_endpoint
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListWebhookEndpoints :many
SELECT id, organization_id, name, target_url, event_types, is_active, timeout_ms, row_version
FROM ntf.webhook_endpoint
WHERE deleted_at IS NULL
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: CountWebhookEndpoints :one
SELECT count(*)::bigint
FROM ntf.webhook_endpoint
WHERE deleted_at IS NULL;

-- name: UpdateWebhookEndpoint :one
UPDATE ntf.webhook_endpoint
SET name = $3, target_url = $4, event_types = $5, is_active = $6, timeout_ms = $7, updated_by = $8
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: DeleteWebhookEndpoint :execrows
UPDATE ntf.webhook_endpoint
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: GetWebhookDelivery :one
SELECT id, organization_id, endpoint_id, event_id, event_type, payload, signature_hmac,
       status, attempt_count, max_attempts, next_retry_at, http_status, last_error, row_version
FROM ntf.webhook_delivery
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListWebhookDeliveries :many
SELECT id, organization_id, endpoint_id, event_id, event_type, status, attempt_count,
       max_attempts, next_retry_at, http_status, last_error, created_at, row_version
FROM ntf.webhook_delivery
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountWebhookDeliveries :one
SELECT count(*)::bigint
FROM ntf.webhook_delivery
WHERE deleted_at IS NULL;

-- name: UpdateWebhookDeliveryAttempt :one
UPDATE ntf.webhook_delivery
SET status = $3, attempt_count = $4, next_retry_at = $5, http_status = $6, last_error = $7, updated_by = $8
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: RecordInboundWebhookLog :one
INSERT INTO ntf.inbound_webhook_log (
    organization_id, provider, event_key, signature_valid, payload, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, organization_id, provider, event_key, signature_valid, received_at, row_version;

-- name: InsertOutbox :exec
INSERT INTO ntf.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM ntf.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE ntf.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;
