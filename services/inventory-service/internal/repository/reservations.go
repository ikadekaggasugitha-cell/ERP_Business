package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// CreateReservationAndEmit locks available stock_balance, increments reserved_qty,
// creates inv.stock_reservation, and appends inventory.stock.reserved to inv.outbox.
func (r *StockRepository) CreateReservationAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateReservationParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateReservationRow, error) {
	var created inventorydb.CreateReservationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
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
		if _, e := q.ReserveStockBalance(ctx, inventorydb.ReserveStockBalanceParams{
			ID:          bal.ID,
			ReservedQty: arg.ReservedQty,
			UpdatedBy:   &arg.CreatedBy,
		}); errors.Is(e, pgx.ErrNoRows) {
			return ErrInsufficientStock
		} else if e != nil {
			return e
		}
		if created, e = q.CreateReservation(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

// IssueAndEmit consumes a reservation Reserved->Consumed, decrements stock_balance on_hand/reserved,
// records an Issue movement, and writes inventory.goods.issued in the same transaction.
func (r *StockRepository) IssueAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.IssueReservationParams, corrID uuid.UUID, moveDate pgtype.Date, ev inventorydb.InsertOutboxParams) (int32, int64, error) {
	var newVer int32
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		res, e := q.GetReservation(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		v, e := q.IssueReservation(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		newVer = v
		affected = 1

		bal, e := q.LockStockBalanceForItemWarehouse(ctx, inventorydb.LockStockBalanceForItemWarehouseParams{
			OrganizationID: res.OrganizationID,
			WarehouseID:    res.WarehouseID,
			ItemID:         res.ItemID,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrInsufficientStock
		}
		if e != nil {
			return e
		}
		if _, e := q.ConsumeReservedStockBalance(ctx, inventorydb.ConsumeReservedStockBalanceParams{
			ID:        bal.ID,
			OnHandQty: res.ReservedQty,
			UpdatedBy: arg.UpdatedBy,
		}); errors.Is(e, pgx.ErrNoRows) {
			return ErrInsufficientStock
		} else if e != nil {
			return e
		}
		qtyRat := platform.NumericToRat(res.ReservedQty)
		if qtyRat == nil {
			qtyRat = new(big.Rat)
		}
		negNum, e := platform.RatToNumeric(new(big.Rat).Neg(qtyRat), 4)
		if e != nil {
			return e
		}
		actor := res.OrganizationID
		if arg.UpdatedBy != nil {
			actor = *arg.UpdatedBy
		}
		ref := res.SalesOrderRef
		if _, e := q.CreateStockMovement(ctx, inventorydb.CreateStockMovementParams{
			OrganizationID:    res.OrganizationID,
			MovementDate:      moveDate,
			WarehouseID:       res.WarehouseID,
			ItemID:            res.ItemID,
			MovementType:      "Issue",
			Quantity:          negNum,
			SourceDocumentRef: &ref,
			CorrelationID:     corrID,
			CreatedBy:         actor,
		}); e != nil {
			return e
		}
		return q.InsertOutbox(ctx, ev)
	})
	return newVer, affected, err
}

// ReleaseReservation releases a Reserved reservation back to available balance.
func (r *StockRepository) ReleaseReservation(ctx context.Context, scope []uuid.UUID, arg inventorydb.ReleaseReservationParams) (int32, int64, error) {
	var newVer int32
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		res, e := q.GetReservation(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		v, e := q.ReleaseReservation(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		newVer = v
		affected = 1
		bal, e := q.LockStockBalanceForItemWarehouse(ctx, inventorydb.LockStockBalanceForItemWarehouseParams{
			OrganizationID: res.OrganizationID,
			WarehouseID:    res.WarehouseID,
			ItemID:         res.ItemID,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		_, e = q.ReleaseStockBalance(ctx, inventorydb.ReleaseStockBalanceParams{
			ID:          bal.ID,
			ReservedQty: res.ReservedQty,
			UpdatedBy:   arg.UpdatedBy,
		})
		return e
	})
	return newVer, affected, err
}

// GetByID fetches one stock reservation.
func (r *StockRepository) GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetReservationRow, error) {
	var out inventorydb.GetReservationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetReservation(ctx, id)
		return e
	})
	return out, err
}

// ListWithCount returns paginated reservations and total count.
func (r *StockRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListReservationsParams) ([]inventorydb.ListReservationsRow, int64, error) {
	var rows []inventorydb.ListReservationsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListReservations(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountReservations(ctx)
		return e
	})
	return rows, total, err
}
