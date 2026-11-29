// Package repository manages RLS-scoped inventory_db transactions across
// warehouses, stock_balance, partitioned stock_movement, stock_reservation,
// transactional outbox, and consumer deduplication.
package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// ErrInsufficientStock indicates requested stock exceeds available balance.
var ErrInsufficientStock = errors.New("insufficient available stock")

// ErrNoWarehouse indicates no warehouse is provisioned for the organization.
var ErrNoWarehouse = errors.New("no warehouse provisioned for organization")

// StockLineRequest identifies an item, quantity, and unit cost for stock adjustments/receipts/issues.
type StockLineRequest struct {
	ItemID    uuid.UUID
	Qty       pgtype.Numeric
	UnitPrice pgtype.Numeric
}

// StockRepository provides data access for inventory-service.
type StockRepository struct {
	db *platform.DB
	q  *inventorydb.Queries
}

// NewStockRepository creates a StockRepository backed by db.
func NewStockRepository(db *platform.DB) *StockRepository {
	return &StockRepository{db: db, q: inventorydb.New(db.Pool)}
}

// CreateWarehouse inserts a warehouse master record.
func (r *StockRepository) CreateWarehouse(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateWarehouseParams) (inventorydb.CreateWarehouseRow, error) {
	var out inventorydb.CreateWarehouseRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateWarehouse(ctx, arg)
		return e
	})
	return out, err
}

// ListWarehousesWithCount returns paginated warehouses and total row count.
func (r *StockRepository) ListWarehousesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListWarehousesParams) ([]inventorydb.ListWarehousesRow, int64, error) {
	var rows []inventorydb.ListWarehousesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListWarehouses(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountWarehouses(ctx)
		return e
	})
	return rows, total, err
}

// ListStockBalancesWithCount lists stock balances filtered by warehouse/item.
func (r *StockRepository) ListStockBalancesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStockBalancesParams) ([]inventorydb.ListStockBalancesRow, int64, error) {
	var rows []inventorydb.ListStockBalancesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListStockBalances(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountStockBalances(ctx, inventorydb.CountStockBalancesParams{
			WarehouseID: arg.WarehouseID,
			ItemID:      arg.ItemID,
		})
		return e
	})
	return rows, total, err
}

// ListStockMovementsWithCount lists stock movements filtered by warehouse/item.
func (r *StockRepository) ListStockMovementsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStockMovementsParams) ([]inventorydb.ListStockMovementsRow, int64, error) {
	var rows []inventorydb.ListStockMovementsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListStockMovements(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountStockMovements(ctx, inventorydb.CountStockMovementsParams{
			WarehouseID: arg.WarehouseID,
			ItemID:      arg.ItemID,
		})
		return e
	})
	return rows, total, err
}

// RecordStockMovement posts a manual Receipt, Issue, or Adjustment and atomically updates stock_balance.
func (r *StockRepository) RecordStockMovement(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateStockMovementParams, unitCost pgtype.Numeric) (inventorydb.CreateStockMovementRow, error) {
	var created inventorydb.CreateStockMovementRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		qtyRat := platform.NumericToRat(arg.Quantity)
		if qtyRat == nil || qtyRat.Sign() == 0 {
			return errors.New("quantity cannot be zero")
		}
		switch arg.MovementType {
		case "Receipt":
			if qtyRat.Sign() < 0 {
				return errors.New("receipt quantity must be positive")
			}
			if _, e := q.UpsertReceiptBalance(ctx, inventorydb.UpsertReceiptBalanceParams{
				OrganizationID: arg.OrganizationID,
				WarehouseID:    arg.WarehouseID,
				ItemID:         arg.ItemID,
				OnHandQty:      arg.Quantity,
				AvgCost:        unitCost,
				CreatedBy:      arg.CreatedBy,
			}); e != nil {
				return e
			}
		case "Issue":
			absQty := arg.Quantity
			if qtyRat.Sign() < 0 {
				absNum, e := platform.RatToNumeric(new(big.Rat).Abs(qtyRat), 4)
				if e != nil {
					return e
				}
				absQty = absNum
			} else {
				negNum, e := platform.RatToNumeric(new(big.Rat).Neg(qtyRat), 4)
				if e != nil {
					return e
				}
				arg.Quantity = negNum
			}
			bal, e := q.LockStockBalanceForItemWarehouse(ctx, inventorydb.LockStockBalanceForItemWarehouseParams{
				OrganizationID: arg.OrganizationID,
				WarehouseID:    arg.WarehouseID,
				ItemID:         arg.ItemID,
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrInsufficientStock
			}
			if e != nil {
				return e
			}
			if _, e := q.DeductAvailableStockBalance(ctx, inventorydb.DeductAvailableStockBalanceParams{
				ID:        bal.ID,
				OnHandQty: absQty,
				UpdatedBy: &arg.CreatedBy,
			}); errors.Is(e, pgx.ErrNoRows) {
				return ErrInsufficientStock
			} else if e != nil {
				return e
			}
		case "Adjustment":
			if qtyRat.Sign() > 0 {
				if _, e := q.UpsertReceiptBalance(ctx, inventorydb.UpsertReceiptBalanceParams{
					OrganizationID: arg.OrganizationID,
					WarehouseID:    arg.WarehouseID,
					ItemID:         arg.ItemID,
					OnHandQty:      arg.Quantity,
					AvgCost:        unitCost,
					CreatedBy:      arg.CreatedBy,
				}); e != nil {
					return e
				}
			} else {
				absNum, e := platform.RatToNumeric(new(big.Rat).Abs(qtyRat), 4)
				if e != nil {
					return e
				}
				bal, e := q.LockStockBalanceForItemWarehouse(ctx, inventorydb.LockStockBalanceForItemWarehouseParams{
					OrganizationID: arg.OrganizationID,
					WarehouseID:    arg.WarehouseID,
					ItemID:         arg.ItemID,
				})
				if errors.Is(e, pgx.ErrNoRows) {
					return ErrInsufficientStock
				}
				if e != nil {
					return e
				}
				if _, e := q.DeductAvailableStockBalance(ctx, inventorydb.DeductAvailableStockBalanceParams{
					ID:        bal.ID,
					OnHandQty: absNum,
					UpdatedBy: &arg.CreatedBy,
				}); errors.Is(e, pgx.ErrNoRows) {
					return ErrInsufficientStock
				} else if e != nil {
					return e
				}
			}
		}
		var e error
		created, e = q.CreateStockMovement(ctx, arg)
		return e
	})
	return created, err
}

// DrainAndPublish drains unpublished outbox events under row locks and publishes them to Kafka.
func (r *StockRepository) DrainAndPublish(ctx context.Context, pub *eventbus.Publisher, limit int32) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, limit)
		if err != nil {
			return nil, err
		}
		items := make([]eventbus.OutboxItem, len(rows))
		for i, row := range rows {
			items[i] = eventbus.OutboxItem{
				Envelope: eventbus.Envelope{
					EventID:        row.ID.String(),
					EventType:      row.EventType,
					AggregateType:  row.AggregateType,
					AggregateID:    row.AggregateID.String(),
					OccurredAt:     row.CreatedAt.Time,
					CorrelationID:  row.CorrelationID.String(),
					OrganizationID: row.OrganizationID.String(),
					SchemaVersion:  "v1",
					Data:           row.Payload,
				},
				Mark: func(ctx context.Context) error {
					return q.MarkOutboxPublished(ctx, inventorydb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
