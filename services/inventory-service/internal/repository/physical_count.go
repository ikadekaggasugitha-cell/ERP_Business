package repository

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// ErrPhysicalCountAlreadyPosted indicates the stock opname document is already Posted.
var ErrPhysicalCountAlreadyPosted = errors.New("physical count already posted")

// ErrPhysicalCountNoLines indicates the count has no lines to update/post.
var ErrPhysicalCountNoLines = errors.New("physical count has no lines")

// PhysicalCountDetail bundles the physical count header and its item lines.
type PhysicalCountDetail struct {
	Header inventorydb.GetPhysicalCountRow
	Lines  []inventorydb.ListPhysicalCountLinesRow
}

// PhysicalCountLineUpdate specifies the counted quantity for an item during opname.
type PhysicalCountLineUpdate struct {
	ItemID     uuid.UUID
	CountedQty pgtype.Numeric
}

// CreatePhysicalCountSnapshot creates a Physical Count document and snapshots current stock_balance rows for the warehouse.
func (r *StockRepository) CreatePhysicalCountSnapshot(
	ctx context.Context,
	scope []uuid.UUID,
	arg inventorydb.CreatePhysicalCountParams,
	explicitItemIDs []uuid.UUID,
) (PhysicalCountDetail, error) {
	var out PhysicalCountDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreatePhysicalCount(ctx, arg)
		if e != nil {
			return e
		}
		snaps, e := q.ListBalancesByWarehouseForSnapshot(ctx, inventorydb.ListBalancesByWarehouseForSnapshotParams{
			OrganizationID: arg.OrganizationID,
			WarehouseID:    arg.WarehouseID,
		})
		if e != nil {
			return e
		}
		zeroNum, _ := platform.ParseNumeric("0")
		seen := make(map[uuid.UUID]struct{}, len(snaps))
		for _, b := range snaps {
			seen[b.ItemID] = struct{}{}
			if e := q.CreatePhysicalCountLine(ctx, inventorydb.CreatePhysicalCountLineParams{
				OrganizationID:  arg.OrganizationID,
				PhysicalCountID: created.ID,
				ItemID:          b.ItemID,
				SystemQty:       b.OnHandQty,
				CountedQty:      b.OnHandQty,
				VarianceQty:     zeroNum,
				CreatedBy:       arg.CreatedBy,
			}); e != nil {
				return e
			}
		}
		for _, itemID := range explicitItemIDs {
			if _, exists := seen[itemID]; exists {
				continue
			}
			if e := q.CreatePhysicalCountLine(ctx, inventorydb.CreatePhysicalCountLineParams{
				OrganizationID:  arg.OrganizationID,
				PhysicalCountID: created.ID,
				ItemID:          itemID,
				SystemQty:       zeroNum,
				CountedQty:      zeroNum,
				VarianceQty:     zeroNum,
				CreatedBy:       arg.CreatedBy,
			}); e != nil {
				return e
			}
		}
		h, e := q.GetPhysicalCount(ctx, created.ID)
		if e != nil {
			return e
		}
		lines, e := q.ListPhysicalCountLines(ctx, created.ID)
		if e != nil {
			return e
		}
		out = PhysicalCountDetail{Header: h, Lines: lines}
		return nil
	})
	return out, err
}

// ListPhysicalCountsWithCount returns paginated physical counts and total count.
func (r *StockRepository) ListPhysicalCountsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListPhysicalCountsParams) ([]inventorydb.ListPhysicalCountsRow, int64, error) {
	var rows []inventorydb.ListPhysicalCountsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListPhysicalCounts(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountPhysicalCounts(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

// GetPhysicalCountDetail loads a physical count header and all lines.
func (r *StockRepository) GetPhysicalCountDetail(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (PhysicalCountDetail, error) {
	var out PhysicalCountDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetPhysicalCount(ctx, id)
		if e != nil {
			return e
		}
		lines, e := q.ListPhysicalCountLines(ctx, id)
		if e != nil {
			return e
		}
		out = PhysicalCountDetail{Header: h, Lines: lines}
		return nil
	})
	return out, err
}

// UpdatePhysicalCountLines updates counted quantities and recalculates fixed-point variances, moving Draft -> Counted.
func (r *StockRepository) UpdatePhysicalCountLines(
	ctx context.Context,
	scope []uuid.UUID,
	countID, actor uuid.UUID,
	updates []PhysicalCountLineUpdate,
) (PhysicalCountDetail, error) {
	var out PhysicalCountDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetPhysicalCount(ctx, countID)
		if e != nil {
			return e
		}
		if h.Status == "Posted" {
			return ErrPhysicalCountAlreadyPosted
		}
		existingLines, e := q.ListPhysicalCountLines(ctx, countID)
		if e != nil {
			return e
		}
		sysMap := make(map[uuid.UUID]pgtype.Numeric, len(existingLines))
		for _, l := range existingLines {
			sysMap[l.ItemID] = l.SystemQty
		}
		zeroNum, _ := platform.ParseNumeric("0")
		for _, u := range updates {
			sysNum, exists := sysMap[u.ItemID]
			if !exists {
				sysNum = zeroNum
				if e := q.CreatePhysicalCountLine(ctx, inventorydb.CreatePhysicalCountLineParams{
					OrganizationID:  h.OrganizationID,
					PhysicalCountID: h.ID,
					ItemID:          u.ItemID,
					SystemQty:       zeroNum,
					CountedQty:      zeroNum,
					VarianceQty:     zeroNum,
					CreatedBy:       actor,
				}); e != nil {
					return e
				}
			}
			sysRat := platform.NumericToRat(sysNum)
			cntRat := platform.NumericToRat(u.CountedQty)
			if sysRat == nil {
				sysRat = new(big.Rat)
			}
			if cntRat == nil {
				cntRat = new(big.Rat)
			}
			varRat := new(big.Rat).Sub(cntRat, sysRat)
			varNum, e := platform.RatToNumeric(varRat, 4)
			if e != nil {
				return e
			}
			if _, e := q.UpdatePhysicalCountLine(ctx, inventorydb.UpdatePhysicalCountLineParams{
				PhysicalCountID: h.ID,
				CountedQty:      u.CountedQty,
				VarianceQty:     varNum,
				UpdatedBy:       &actor,
				ItemID:          u.ItemID,
			}); e != nil {
				return e
			}
		}
		if _, e := q.MarkPhysicalCountStatus(ctx, inventorydb.MarkPhysicalCountStatusParams{
			ID:         h.ID,
			RowVersion: h.RowVersion,
			Status:     "Counted",
			UpdatedBy:  &actor,
		}); e != nil {
			return e
		}
		updatedH, e := q.GetPhysicalCount(ctx, h.ID)
		if e != nil {
			return e
		}
		lines, e := q.ListPhysicalCountLines(ctx, h.ID)
		if e != nil {
			return e
		}
		out = PhysicalCountDetail{Header: updatedH, Lines: lines}
		return nil
	})
	return out, err
}

// PostPhysicalCount posts all non-zero variance lines as 'Adjustment' stock movements and updates stock_balance.
func (r *StockRepository) PostPhysicalCount(ctx context.Context, scope []uuid.UUID, countID, actor, corrID uuid.UUID) (PhysicalCountDetail, error) {
	var out PhysicalCountDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetPhysicalCount(ctx, countID)
		if e != nil {
			return e
		}
		if h.Status == "Posted" {
			return ErrPhysicalCountAlreadyPosted
		}
		lines, e := q.ListPhysicalCountLines(ctx, h.ID)
		if e != nil {
			return e
		}
		zeroCost, _ := platform.ParseNumeric("0")
		adjusted := 0
		for _, l := range lines {
			varRat := platform.NumericToRat(l.VarianceQty)
			if varRat == nil || varRat.Sign() == 0 {
				continue
			}
			adjusted++
			if varRat.Sign() > 0 {
				if _, e := q.UpsertReceiptBalance(ctx, inventorydb.UpsertReceiptBalanceParams{
					OrganizationID: h.OrganizationID,
					WarehouseID:    h.WarehouseID,
					ItemID:         l.ItemID,
					OnHandQty:      l.VarianceQty,
					AvgCost:        zeroCost,
					CreatedBy:      actor,
				}); e != nil {
					return e
				}
			} else {
				absNum, e := platform.RatToNumeric(new(big.Rat).Abs(varRat), 4)
				if e != nil {
					return e
				}
				bal, e := q.LockStockBalanceForItemWarehouse(ctx, inventorydb.LockStockBalanceForItemWarehouseParams{
					OrganizationID: h.OrganizationID,
					WarehouseID:    h.WarehouseID,
					ItemID:         l.ItemID,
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
					UpdatedBy: &actor,
				}); errors.Is(e, pgx.ErrNoRows) {
					return ErrInsufficientStock
				} else if e != nil {
					return e
				}
			}
			srcRef := h.CountNo
			if _, e := q.CreateStockMovement(ctx, inventorydb.CreateStockMovementParams{
				OrganizationID:    h.OrganizationID,
				MovementDate:      h.CountDate,
				WarehouseID:       h.WarehouseID,
				ItemID:            l.ItemID,
				MovementType:      "Adjustment",
				Quantity:          l.VarianceQty,
				SourceDocumentRef: &srcRef,
				CorrelationID:     corrID,
				CreatedBy:         actor,
			}); e != nil {
				return e
			}
		}
		if _, e := q.MarkPhysicalCountStatus(ctx, inventorydb.MarkPhysicalCountStatusParams{
			ID:         h.ID,
			RowVersion: h.RowVersion,
			Status:     "Posted",
			UpdatedBy:  &actor,
		}); e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"physicalCountId": h.ID.String(),
			"countNo":         h.CountNo,
			"warehouseId":     h.WarehouseID.String(),
			"adjustedLines":   adjusted,
		})
		if e := q.InsertOutbox(ctx, inventorydb.InsertOutboxParams{
			AggregateType:  "PhysicalCount",
			AggregateID:    h.ID,
			EventType:      "inventory.stock_opname.posted",
			Payload:        payload,
			OrganizationID: h.OrganizationID,
			CorrelationID:  corrID,
		}); e != nil {
			return e
		}
		updatedH, e := q.GetPhysicalCount(ctx, h.ID)
		if e != nil {
			return e
		}
		out = PhysicalCountDetail{Header: updatedH, Lines: lines}
		return nil
	})
	return out, err
}
