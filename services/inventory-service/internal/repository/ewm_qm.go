package repository

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// ErrInspectionAlreadyDecided indicates the inspection lot already has a final Usage Decision.
var ErrInspectionAlreadyDecided = errors.New("inspection lot usage decision already recorded")

// ErrInspectionQtyMismatch indicates passed + rejected does not equal inspected quantity.
var ErrInspectionQtyMismatch = errors.New("passedQty + rejectedQty must equal inspectedQty")

// PickPlanLine represents a single batch allocation from FEFO/FIFO picking.
type PickPlanLine struct {
	BatchID      uuid.UUID
	BatchNo      string
	StorageBinID *uuid.UUID
	ExpiryDate   pgtype.Date
	AvailableQty pgtype.Numeric
	PickQty      pgtype.Numeric
}

// PickPlanResult summarizes FEFO/FIFO batch picking allocation and any remaining shortage.
type PickPlanResult struct {
	Strategy    string
	RequiredQty pgtype.Numeric
	Allocated   pgtype.Numeric
	ShortageQty pgtype.Numeric
	Lines       []PickPlanLine
}

// CreateStorageBin creates an EWM storage bin inside a warehouse.
func (r *StockRepository) CreateStorageBin(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateStorageBinParams) (inventorydb.CreateStorageBinRow, error) {
	var out inventorydb.CreateStorageBinRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateStorageBin(ctx, arg)
		return e
	})
	return out, err
}

// ListStorageBinsWithCount lists EWM storage bins filtered optionally by warehouse.
func (r *StockRepository) ListStorageBinsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStorageBinsParams) ([]inventorydb.ListStorageBinsRow, int64, error) {
	var rows []inventorydb.ListStorageBinsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListStorageBins(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountStorageBins(ctx, arg.WarehouseID)
		return e
	})
	return rows, total, err
}

// CreateStockBatch inserts a traceable batch/lot/serial record.
func (r *StockRepository) CreateStockBatch(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateStockBatchParams) (inventorydb.CreateStockBatchRow, error) {
	var out inventorydb.CreateStockBatchRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateStockBatch(ctx, arg)
		return e
	})
	return out, err
}

// ListStockBatchesWithCount lists stock batches ordered by FEFO expiry.
func (r *StockRepository) ListStockBatchesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStockBatchesParams) ([]inventorydb.ListStockBatchesRow, int64, error) {
	var rows []inventorydb.ListStockBatchesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListStockBatches(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountStockBatches(ctx, inventorydb.CountStockBatchesParams{
			WarehouseID: arg.WarehouseID,
			ItemID:      arg.ItemID,
		})
		return e
	})
	return rows, total, err
}

// AllocatePickPlan allocates unrestricted batches deterministically via FEFO or FIFO using *big.Rat.
func AllocatePickPlan(strategy string, required pgtype.Numeric, candidates []inventorydb.ListPickableBatchesFEFORow) (PickPlanResult, error) {
	reqRat := platform.NumericToRat(required)
	if reqRat == nil || reqRat.Sign() <= 0 {
		return PickPlanResult{}, errors.New("requiredQty must be > 0")
	}
	remaining := new(big.Rat).Set(reqRat)
	allocated := new(big.Rat)
	lines := make([]PickPlanLine, 0)
	for _, b := range candidates {
		if remaining.Sign() <= 0 {
			break
		}
		avail := platform.NumericToRat(b.OnHandQty)
		if avail == nil || avail.Sign() <= 0 {
			continue
		}
		take := new(big.Rat).Set(avail)
		if remaining.Cmp(avail) < 0 {
			take = new(big.Rat).Set(remaining)
		}
		pickNum, err := platform.RatToNumeric(take, 4)
		if err != nil {
			return PickPlanResult{}, err
		}
		lines = append(lines, PickPlanLine{
			BatchID:      b.ID,
			BatchNo:      b.BatchNo,
			StorageBinID: b.StorageBinID,
			ExpiryDate:   b.ExpiryDate,
			AvailableQty: b.OnHandQty,
			PickQty:      pickNum,
		})
		allocated.Add(allocated, take)
		remaining.Sub(remaining, take)
	}
	if remaining.Sign() < 0 {
		remaining = new(big.Rat)
	}
	allocNum, _ := platform.RatToNumeric(allocated, 4)
	shortNum, _ := platform.RatToNumeric(remaining, 4)
	return PickPlanResult{
		Strategy:    strategy,
		RequiredQty: required,
		Allocated:   allocNum,
		ShortageQty: shortNum,
		Lines:       lines,
	}, nil
}

// BuildPickPlan computes an EWM FEFO or FIFO pick plan from live unrestricted stock_batch rows.
func (r *StockRepository) BuildPickPlan(ctx context.Context, scope []uuid.UUID, orgID, warehouseID, itemID uuid.UUID, strategy string, required pgtype.Numeric) (PickPlanResult, error) {
	var res PickPlanResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var rows []inventorydb.ListPickableBatchesFEFORow
		if strategy == "FIFO" {
			fifoRows, e := q.ListPickableBatchesFIFO(ctx, inventorydb.ListPickableBatchesFIFOParams{
				OrganizationID: orgID,
				WarehouseID:    warehouseID,
				ItemID:         itemID,
			})
			if e != nil {
				return e
			}
			for _, fr := range fifoRows {
				rows = append(rows, inventorydb.ListPickableBatchesFEFORow(fr))
			}
		} else {
			strategy = "FEFO"
			var e error
			rows, e = q.ListPickableBatchesFEFO(ctx, inventorydb.ListPickableBatchesFEFOParams{
				OrganizationID: orgID,
				WarehouseID:    warehouseID,
				ItemID:         itemID,
			})
			if e != nil {
				return e
			}
		}
		var e error
		res, e = AllocatePickPlan(strategy, required, rows)
		return e
	})
	return res, err
}

// CreateInspectionPlan creates a QM inspection plan master record.
func (r *StockRepository) CreateInspectionPlan(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateInspectionPlanParams) (inventorydb.CreateInspectionPlanRow, error) {
	var out inventorydb.CreateInspectionPlanRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateInspectionPlan(ctx, arg)
		return e
	})
	return out, err
}

// ListInspectionPlansWithCount lists QM inspection plans with total count.
func (r *StockRepository) ListInspectionPlansWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListInspectionPlansParams) ([]inventorydb.ListInspectionPlansRow, int64, error) {
	var rows []inventorydb.ListInspectionPlansRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListInspectionPlans(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountInspectionPlans(ctx)
		return e
	})
	return rows, total, err
}

// CreateInspectionLot registers a quality inspection lot.
func (r *StockRepository) CreateInspectionLot(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateInspectionLotParams) (inventorydb.CreateInspectionLotRow, error) {
	var out inventorydb.CreateInspectionLotRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateInspectionLot(ctx, arg)
		return e
	})
	return out, err
}

// ListInspectionLotsWithCount lists QM inspection lots optionally filtered by status.
func (r *StockRepository) ListInspectionLotsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListInspectionLotsParams) ([]inventorydb.ListInspectionLotsRow, int64, error) {
	var rows []inventorydb.ListInspectionLotsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListInspectionLots(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountInspectionLots(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

// DecideInspectionLot records the QM Usage Decision, releases/adjusts stock, updates linked batch, and emits an outbox event.
func (r *StockRepository) DecideInspectionLot(
	ctx context.Context,
	scope []uuid.UUID,
	lotID, actor, corrID uuid.UUID,
	decision string,
	passedQty, rejectedQty pgtype.Numeric,
	capaNotes *string,
) (inventorydb.RecordInspectionDecisionRow, error) {
	var out inventorydb.RecordInspectionDecisionRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		lot, e := q.GetInspectionLot(ctx, lotID)
		if e != nil {
			return e
		}
		if lot.UsageDecision != "Pending" {
			return ErrInspectionAlreadyDecided
		}
		inspRat := platform.NumericToRat(lot.InspectedQty)
		passRat := platform.NumericToRat(passedQty)
		rejRat := platform.NumericToRat(rejectedQty)
		if inspRat == nil || passRat == nil || rejRat == nil || passRat.Sign() < 0 || rejRat.Sign() < 0 {
			return ErrInspectionQtyMismatch
		}
		if new(big.Rat).Add(passRat, rejRat).Cmp(inspRat) != 0 {
			return ErrInspectionQtyMismatch
		}

		lotStatus := "Accepted"
		if passRat.Sign() == 0 {
			lotStatus = "Rejected"
		} else if rejRat.Sign() > 0 {
			lotStatus = "Partial"
		}

		updated, e := q.RecordInspectionDecision(ctx, inventorydb.RecordInspectionDecisionParams{
			ID:            lot.ID,
			PassedQty:     passedQty,
			RejectedQty:   rejectedQty,
			Status:        lotStatus,
			UsageDecision: decision,
			CapaNotes:     capaNotes,
			DecidedBy:     &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrInspectionAlreadyDecided
		}
		if e != nil {
			return e
		}

		today := pgtype.Date{Time: time.Now().UTC(), Valid: true}
		zeroCost, _ := platform.ParseNumeric("0")
		srcRef := lot.LotNo

		if decision == "ReleaseUnrestricted" && passRat.Sign() > 0 {
			if _, e := q.UpsertReceiptBalance(ctx, inventorydb.UpsertReceiptBalanceParams{
				OrganizationID: lot.OrganizationID,
				WarehouseID:    lot.WarehouseID,
				ItemID:         lot.ItemID,
				OnHandQty:      passedQty,
				AvgCost:        zeroCost,
				CreatedBy:      actor,
			}); e != nil {
				return e
			}
			if _, e := q.CreateStockMovement(ctx, inventorydb.CreateStockMovementParams{
				OrganizationID:    lot.OrganizationID,
				MovementDate:      today,
				WarehouseID:       lot.WarehouseID,
				ItemID:            lot.ItemID,
				MovementType:      "Receipt",
				Quantity:          passedQty,
				SourceDocumentRef: &srcRef,
				CorrelationID:     corrID,
				CreatedBy:         actor,
			}); e != nil {
				return e
			}
			if lot.BatchID != nil {
				_ = q.UpdateStockBatchRelease(ctx, inventorydb.UpdateStockBatchReleaseParams{
					ID:            *lot.BatchID,
					OnHandQty:     passedQty,
					QuarantineQty: passedQty,
					Status:        "Unrestricted",
					UpdatedBy:     &actor,
				})
			}
		} else if lot.BatchID != nil && rejRat.Sign() > 0 {
			zeroQty, _ := platform.ParseNumeric("0")
			_ = q.UpdateStockBatchRelease(ctx, inventorydb.UpdateStockBatchReleaseParams{
				ID:            *lot.BatchID,
				OnHandQty:     zeroQty,
				QuarantineQty: rejRatToNumericOrZero(rejRat),
				Status:        "Blocked",
				UpdatedBy:     &actor,
			})
		}

		payload, _ := json.Marshal(map[string]any{
			"inspectionLotId": lot.ID.String(),
			"lotNo":           lot.LotNo,
			"itemId":          lot.ItemID.String(),
			"usageDecision":   decision,
			"status":          lotStatus,
			"passedQty":       platform.FormatNumeric(passedQty, 4),
			"rejectedQty":     platform.FormatNumeric(rejectedQty, 4),
		})
		if e := q.InsertOutbox(ctx, inventorydb.InsertOutboxParams{
			AggregateType:  "InspectionLot",
			AggregateID:    lot.ID,
			EventType:      "inventory.qm.decision_recorded",
			Payload:        payload,
			OrganizationID: lot.OrganizationID,
			CorrelationID:  corrID,
		}); e != nil {
			return e
		}
		out = updated
		return nil
	})
	return out, err
}

func rejRatToNumericOrZero(r *big.Rat) pgtype.Numeric {
	n, err := platform.RatToNumeric(r, 4)
	if err != nil {
		z, _ := platform.ParseNumeric("0")
		return z
	}
	return n
}
