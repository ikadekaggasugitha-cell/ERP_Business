-- sqlc queries for sales-service (SO + lines + deliveries + outbox + consumer dedup + cache).

-- name: CreateSalesOrder :one
INSERT INTO so.sales_order (
    organization_id, so_no, customer_id, order_date, currency_code,
    total_amount, quotation_id, correlation_id, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, status, row_version;

-- name: CreateSalesOrderLine :exec
INSERT INTO so.so_line (
    organization_id, sales_order_id, line_no, item_id, order_qty, unit_price,
    discount_amount, tax_amount, net_amount, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetSalesOrder :one
SELECT id, organization_id, so_no, customer_id, order_date, currency_code, total_amount, status, credit_check_status, quotation_id, correlation_id, row_version
FROM so.sales_order
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListSalesOrderLines :many
SELECT id, organization_id, sales_order_id, line_no, item_id, order_qty, unit_price, discount_amount, tax_amount, net_amount, delivered_qty, row_version
FROM so.so_line
WHERE sales_order_id = $1 AND deleted_at IS NULL
ORDER BY line_no;

-- name: ListSalesOrders :many
SELECT id, organization_id, so_no, customer_id, order_date, currency_code, total_amount, status, credit_check_status, quotation_id, row_version
FROM so.sales_order
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY order_date DESC, so_no DESC
LIMIT $1 OFFSET $2;

-- name: CountSalesOrders :one
SELECT count(*)
FROM so.sales_order
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: UpdateDraftSalesOrder :one
UPDATE so.sales_order
SET customer_id = $3,
    order_date = $4,
    currency_code = $5,
    total_amount = $6,
    updated_by = $7
WHERE id = $1 AND row_version = $2 AND status = 'Draft' AND deleted_at IS NULL
RETURNING row_version;

-- name: DeleteSalesOrderLines :exec
DELETE FROM so.so_line
WHERE sales_order_id = $1;

-- name: SoftDeleteDraftSalesOrder :execrows
UPDATE so.sales_order
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND status = 'Draft' AND deleted_at IS NULL;

-- name: ConfirmSalesOrder :one
UPDATE so.sales_order
SET status = 'Confirmed', credit_check_status = $4, updated_by = $3
WHERE id = $1 AND status = 'Draft' AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: CancelSalesOrder :execrows
UPDATE so.sales_order
SET status = 'Cancelled', updated_by = $2
WHERE id = $1 AND status NOT IN ('Delivered', 'Invoiced', 'Cancelled') AND deleted_at IS NULL;

-- name: CreateDelivery :one
INSERT INTO so.delivery (
    organization_id, delivery_no, sales_order_id, warehouse_id, delivery_date, status, correlation_id, created_by
) VALUES ($1, $2, $3, $4, $5, 'Delivered', $6, $7)
RETURNING id, delivery_no, status, row_version;

-- name: CreateDeliveryLine :exec
INSERT INTO so.delivery_line (
    organization_id, delivery_id, so_line_id, line_no, item_id, delivered_qty, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: MarkSOLinesDelivered :exec
UPDATE so.so_line
SET delivered_qty = order_qty, updated_by = $2
WHERE sales_order_id = $1 AND deleted_at IS NULL;

-- name: MarkSalesOrderDelivered :one
UPDATE so.sales_order
SET status = 'Delivered', updated_by = $3
WHERE id = $1 AND row_version = $2 AND status = 'Confirmed' AND deleted_at IS NULL
RETURNING row_version;

-- name: GetDelivery :one
SELECT id, organization_id, delivery_no, sales_order_id, warehouse_id, delivery_date, status, correlation_id, row_version
FROM so.delivery
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListDeliveryLines :many
SELECT id, organization_id, delivery_id, so_line_id, line_no, item_id, delivered_qty, row_version
FROM so.delivery_line
WHERE delivery_id = $1 AND deleted_at IS NULL
ORDER BY line_no;

-- name: ListDeliveries :many
SELECT id, organization_id, delivery_no, sales_order_id, warehouse_id, delivery_date, status, row_version
FROM so.delivery
WHERE deleted_at IS NULL
ORDER BY delivery_date DESC, delivery_no DESC
LIMIT $1 OFFSET $2;

-- name: CountDeliveries :one
SELECT count(*)
FROM so.delivery
WHERE deleted_at IS NULL;

-- name: CreateSalesQuotation :one
INSERT INTO so.sales_quotation (
    organization_id, quotation_no, customer_id, quotation_date, valid_until,
    currency_code, total_amount, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, 'Open', $8)
RETURNING id, organization_id, quotation_no, customer_id, quotation_date, valid_until, currency_code, total_amount, status, sales_order_id, row_version;

-- name: CreateSalesQuotationLine :exec
INSERT INTO so.sales_quotation_line (
    organization_id, quotation_id, line_no, item_id, order_qty, unit_price, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetSalesQuotation :one
SELECT id, organization_id, quotation_no, customer_id, quotation_date, valid_until, currency_code, total_amount, status, sales_order_id, row_version
FROM so.sales_quotation
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetSalesQuotationForUpdate :one
SELECT id, organization_id, quotation_no, customer_id, quotation_date, valid_until, currency_code, total_amount, status, sales_order_id, row_version
FROM so.sales_quotation
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;

-- name: ListSalesQuotationLines :many
SELECT id, organization_id, quotation_id, line_no, item_id, order_qty, unit_price, row_version
FROM so.sales_quotation_line
WHERE quotation_id = $1 AND deleted_at IS NULL
ORDER BY line_no;

-- name: ListSalesQuotations :many
SELECT id, organization_id, quotation_no, customer_id, quotation_date, valid_until, currency_code, total_amount, status, sales_order_id, row_version
FROM so.sales_quotation
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR lower(status) = lower(sqlc.narg(status)))
ORDER BY quotation_date DESC, quotation_no DESC
LIMIT $1 OFFSET $2;

-- name: CountSalesQuotations :one
SELECT count(*)
FROM so.sales_quotation
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR lower(status) = lower(sqlc.narg(status)));

-- name: MarkSalesQuotationConverted :one
UPDATE so.sales_quotation
SET status = 'Converted', sales_order_id = $2, updated_by = $3
WHERE id = $1 AND status <> 'Converted' AND deleted_at IS NULL
RETURNING id, organization_id, quotation_no, customer_id, quotation_date, valid_until, currency_code, total_amount, status, sales_order_id, row_version;

-- name: InsertOutbox :exec
INSERT INTO so.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM so.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE so.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: MarkEventProcessed :execrows
INSERT INTO so.processed_event (event_id, event_type)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;

-- name: UpsertMasterdataCache :exec
INSERT INTO so.masterdata_cache (organization_id, party_id, code, name, party_type, credit_limit, is_credit_blocked)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (organization_id, party_id) DO UPDATE
SET code = EXCLUDED.code,
    name = EXCLUDED.name,
    party_type = EXCLUDED.party_type,
    credit_limit = EXCLUDED.credit_limit,
    is_credit_blocked = EXCLUDED.is_credit_blocked,
    updated_at = now();

-- name: GetCustomerCreditInfo :one
SELECT credit_limit, is_credit_blocked
FROM so.masterdata_cache
WHERE organization_id = $1 AND party_id = $2;

-- name: SumCustomerOpenSalesOrders :one
SELECT COALESCE(SUM(total_amount), 0)::numeric(20,4) AS exposure
FROM so.sales_order
WHERE customer_id = $1
  AND status = 'Confirmed'
  AND deleted_at IS NULL
  AND id <> $2;

-- name: CreatePricingCondition :one
INSERT INTO so.pricing_condition (
    organization_id, code, name, condition_type, customer_id, item_id,
    min_qty, value, priority, valid_from, valid_to, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
RETURNING id, organization_id, code, name, condition_type, customer_id, item_id, min_qty, value, priority, valid_from, valid_to, is_active, row_version;

-- name: ListPricingConditions :many
SELECT id, organization_id, code, name, condition_type, customer_id, item_id, min_qty, value, priority, valid_from, valid_to, is_active, row_version
FROM so.pricing_condition
WHERE deleted_at IS NULL
ORDER BY priority ASC, code ASC
LIMIT $1 OFFSET $2;

-- name: CountPricingConditions :one
SELECT count(*)
FROM so.pricing_condition
WHERE deleted_at IS NULL;

-- name: ListActivePricingConditionsForDate :many
SELECT id, organization_id, code, name, condition_type, customer_id, item_id, min_qty, value, priority, valid_from, valid_to, is_active, row_version
FROM so.pricing_condition
WHERE deleted_at IS NULL
  AND is_active = true
  AND (valid_from IS NULL OR valid_from <= sqlc.arg(as_of)::date)
  AND (valid_to IS NULL OR valid_to >= sqlc.arg(as_of)::date)
ORDER BY priority ASC, code ASC;

-- name: DeletePricingCondition :execrows
UPDATE so.pricing_condition
SET deleted_at = now(), updated_by = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateFreightOrder :one
INSERT INTO so.freight_order (
    organization_id, freight_no, carrier_name, vehicle_no, driver_name,
    origin_warehouse_id, destination_address, dispatch_date, expected_arrival_date,
    freight_cost, currency_code, status, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'Planned', $12
)
RETURNING id, organization_id, freight_no, carrier_name, vehicle_no, driver_name,
          origin_warehouse_id, destination_address, dispatch_date, expected_arrival_date,
          actual_arrival_date, freight_cost, currency_code, status, row_version;

-- name: CreateFreightOrderDelivery :exec
INSERT INTO so.freight_order_delivery (
    organization_id, freight_order_id, delivery_id, weight_kg, package_count, created_by
) VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetFreightOrder :one
SELECT id, organization_id, freight_no, carrier_name, vehicle_no, driver_name,
       origin_warehouse_id, destination_address, dispatch_date, expected_arrival_date,
       actual_arrival_date, freight_cost, currency_code, status, row_version
FROM so.freight_order
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListFreightOrderDeliveries :many
SELECT id, organization_id, freight_order_id, delivery_id, weight_kg, package_count, row_version
FROM so.freight_order_delivery
WHERE freight_order_id = $1 AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: ListFreightOrders :many
SELECT id, organization_id, freight_no, carrier_name, vehicle_no, driver_name,
       origin_warehouse_id, destination_address, dispatch_date, expected_arrival_date,
       actual_arrival_date, freight_cost, currency_code, status, row_version
FROM so.freight_order
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY dispatch_date DESC, created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountFreightOrders :one
SELECT count(*)
FROM so.freight_order
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: TransitionFreightOrderStatus :one
UPDATE so.freight_order
SET status = $3,
    actual_arrival_date = COALESCE($4, actual_arrival_date),
    updated_by = $5
WHERE id = $1 AND status = $2 AND deleted_at IS NULL
RETURNING id, organization_id, freight_no, carrier_name, vehicle_no, driver_name,
          origin_warehouse_id, destination_address, dispatch_date, expected_arrival_date,
          actual_arrival_date, freight_cost, currency_code, status, row_version;

-- name: CreateSalesReturn :one
INSERT INTO so.sales_return (
    organization_id, rma_no, sales_order_id, customer_id, return_type,
    reason, tax_invoice_no, total_amount, currency_code, status, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, 'Draft', $10
)
RETURNING id, organization_id, rma_no, sales_order_id, customer_id, return_type,
          reason, tax_invoice_no, total_amount, currency_code, status, created_by, row_version;

-- name: GetSalesReturn :one
SELECT id, organization_id, rma_no, sales_order_id, customer_id, return_type,
       reason, tax_invoice_no, total_amount, currency_code, status, created_by, row_version
FROM so.sales_return
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListSalesReturns :many
SELECT id, organization_id, rma_no, sales_order_id, customer_id, return_type,
       reason, tax_invoice_no, total_amount, currency_code, status, created_by, row_version
FROM so.sales_return
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC, rma_no DESC
LIMIT $1 OFFSET $2;

-- name: CountSalesReturns :one
SELECT count(*)
FROM so.sales_return
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: TransitionSalesReturnStatus :one
UPDATE so.sales_return
SET status = $3,
    updated_by = $4
WHERE id = $1 AND status = $2 AND deleted_at IS NULL
RETURNING id, organization_id, rma_no, sales_order_id, customer_id, return_type,
          reason, tax_invoice_no, total_amount, currency_code, status, created_by, row_version;
