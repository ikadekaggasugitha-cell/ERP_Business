package repository

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// CapacityWindow is a busy [Start, End) interval on a work center.
type CapacityWindow struct {
	Start time.Time
	End   time.Time
}

func ratToDurationSeconds(r *big.Rat) time.Duration {
	secs := new(big.Rat).Mul(r, big.NewRat(3600, 1))
	n := new(big.Int).Quo(secs.Num(), secs.Denom())
	return time.Duration(n.Int64()) * time.Second
}

// PlanFiniteCapacity finds the earliest schedule window for requiredHours on a
// work center, skipping busy windows and non-working time (Mon-Fri 08:00 UTC,
// capacityHoursPerDay per day). Multi-day jobs split across working days and
// the returned End is the end of the last allocated segment.
func PlanFiniteCapacity(earliest time.Time, capacityHoursPerDay, requiredHours *big.Rat, busy []CapacityWindow) (time.Time, time.Time, error) {
	if capacityHoursPerDay == nil || capacityHoursPerDay.Sign() <= 0 {
		return time.Time{}, time.Time{}, httpx.Unprocessable("INVALID_CAPACITY", "kapasitas harian work center harus > 0")
	}
	if requiredHours == nil || requiredHours.Sign() <= 0 {
		return time.Time{}, time.Time{}, httpx.BadRequest("requiredHours harus > 0")
	}
	capDur := ratToDurationSeconds(capacityHoursPerDay)
	if capDur <= 0 {
		return time.Time{}, time.Time{}, httpx.Unprocessable("INVALID_CAPACITY", "kapasitas harian work center terlalu kecil")
	}
	if capDur > 24*time.Hour {
		capDur = 24 * time.Hour
	}
	need := ratToDurationSeconds(requiredHours)
	if need <= 0 {
		return time.Time{}, time.Time{}, httpx.BadRequest("requiredHours terlalu kecil")
	}

	sorted := append([]CapacityWindow(nil), busy...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start.Before(sorted[j].Start) })

	earliest = earliest.UTC()
	day := time.Date(earliest.Year(), earliest.Month(), earliest.Day(), 8, 0, 0, 0, time.UTC)
	var planStart, planEnd time.Time
	for i := 0; i < 3660; i++ {
		if !isWorkday(day) {
			day = day.AddDate(0, 0, 1)
			continue
		}
		dayEnd := day.Add(capDur)
		if dayEnd.After(earliest) {
			availStart := day
			if earliest.After(availStart) {
				availStart = earliest
			}
			cursor := availStart
			free := make([][2]time.Time, 0, len(sorted)+1)
			for _, b := range sorted {
				if !b.End.After(cursor) {
					continue
				}
				if !b.Start.Before(dayEnd) {
					break
				}
				if b.Start.After(cursor) {
					free = append(free, [2]time.Time{cursor, b.Start})
				}
				if b.End.After(cursor) {
					cursor = b.End
				}
				if !cursor.Before(dayEnd) {
					break
				}
			}
			if cursor.Before(dayEnd) {
				free = append(free, [2]time.Time{cursor, dayEnd})
			}
			for _, iv := range free {
				s, e := iv[0], iv[1]
				if !e.After(availStart) {
					continue
				}
				if s.Before(availStart) {
					s = availStart
				}
				if !e.After(s) {
					continue
				}
				avail := e.Sub(s)
				take := need
				if avail < take {
					take = avail
				}
				if planStart.IsZero() {
					planStart = s
				}
				planEnd = s.Add(take)
				need -= take
				if need <= 0 {
					return planStart, planEnd, nil
				}
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return time.Time{}, time.Time{}, httpx.Unprocessable("CAPACITY_UNAVAILABLE", "tidak ada slot kapasitas dalam horizon perencanaan")
}

func isWorkday(t time.Time) bool {
	wd := t.Weekday()
	return wd != time.Saturday && wd != time.Sunday
}

// CreateMTOWorkOrderAndEmit inserts a make-to-order work order and its outbox event.
func (r *WorkOrderRepository) CreateMTOWorkOrderAndEmit(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.CreateMTOWorkOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateMTOWorkOrderRow, error) {
	var out manufacturingdb.CreateMTOWorkOrderRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateMTOWorkOrder(ctx, arg)
		if e != nil {
			return e
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = created
		return nil
	})
	return out, err
}

// GetMTO returns an MTO/MTS work order with pegging and schedule fields.
func (r *WorkOrderRepository) GetMTO(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (manufacturingdb.GetMTOWorkOrderRow, error) {
	var out manufacturingdb.GetMTOWorkOrderRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetMTOWorkOrder(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = row
		return nil
	})
	return out, err
}

// ScheduleWorkOrderAndEmit stores planned start/end on a work order using optimistic locking.
func (r *WorkOrderRepository) ScheduleWorkOrderAndEmit(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.ScheduleWorkOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.ScheduleWorkOrderRow, error) {
	var out manufacturingdb.ScheduleWorkOrderRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.ScheduleWorkOrder(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("VERSION_CONFLICT", "work order tidak ditemukan atau rowVersion tidak cocok")
		}
		if e != nil {
			return e
		}
		ev.AggregateID = row.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, err
}

// CreateCoProductAndEmit inserts a co-product/by-product and enforces that the
// total cost share for the BOM does not exceed 100%.
func (r *WorkOrderRepository) CreateCoProductAndEmit(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.CreateBomCoProductParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateBomCoProductRow, error) {
	var out manufacturingdb.CreateBomCoProductRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		existing, e := q.SumBomCoProductShare(ctx, arg.BomID)
		if e != nil {
			return e
		}
		sum := platform.NumericToRat(existing)
		add := platform.NumericToRat(arg.CostSharePct)
		if sum == nil || add == nil {
			return httpx.BadRequest("costSharePct tidak valid")
		}
		if new(big.Rat).Add(sum, add).Cmp(big.NewRat(100, 1)) > 0 {
			return httpx.Unprocessable("CO_PRODUCT_SHARE_EXCEEDED", "total costSharePct co-product tidak boleh melebihi 100")
		}
		created, e := q.CreateBomCoProduct(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "co-product untuk item ini sudah ada pada BOM")
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = created
		return nil
	})
	return out, err
}

// ListCoProducts lists co-products/by-products of a BOM.
func (r *WorkOrderRepository) ListCoProducts(ctx context.Context, scope []uuid.UUID, bomID uuid.UUID) ([]manufacturingdb.ListBomCoProductsRow, error) {
	var rows []manufacturingdb.ListBomCoProductsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListBomCoProducts(ctx, bomID)
		return e
	})
	return rows, err
}

// CreateRepetitiveOrderAndEmit inserts a repetitive manufacturing order.
func (r *WorkOrderRepository) CreateRepetitiveOrderAndEmit(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.CreateRepetitiveOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateRepetitiveOrderRow, error) {
	var out manufacturingdb.CreateRepetitiveOrderRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateRepetitiveOrder(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "nomor repetitive order sudah dipakai")
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = created
		return nil
	})
	return out, err
}

// GetRepetitiveOrder returns a repetitive order by id.
func (r *WorkOrderRepository) GetRepetitiveOrder(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (manufacturingdb.GetRepetitiveOrderRow, error) {
	var out manufacturingdb.GetRepetitiveOrderRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetRepetitiveOrder(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = row
		return nil
	})
	return out, err
}

// ListRepetitiveOrdersWithCount lists repetitive orders and total count.
func (r *WorkOrderRepository) ListRepetitiveOrdersWithCount(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.ListRepetitiveOrdersParams) ([]manufacturingdb.ListRepetitiveOrdersRow, int64, error) {
	var rows []manufacturingdb.ListRepetitiveOrdersRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListRepetitiveOrders(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountRepetitiveOrders(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

// BackflushRepetitiveOrderAndEmit reports backflushed production and emits an event.
func (r *WorkOrderRepository) BackflushRepetitiveOrderAndEmit(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.BackflushRepetitiveOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.BackflushRepetitiveOrderRow, error) {
	var out manufacturingdb.BackflushRepetitiveOrderRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.BackflushRepetitiveOrder(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("VERSION_CONFLICT", "repetitive order tidak dapat di-backflush (status/rowVersion/qty melebihi plannedQty)")
		}
		if e != nil {
			return e
		}
		ev.AggregateID = row.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, err
}

// CapacityPlanInput is the scheduling request for WorkOrderRepository.ScheduleCapacityAndEmit.
type CapacityPlanInput struct {
	OrganizationID uuid.UUID
	WorkCenterID   uuid.UUID
	WorkOrderID    *uuid.UUID
	OperationName  string
	StepNo         int32
	EarliestStart  time.Time
	RequiredHours  *big.Rat
	Sequence       int32
	CreatedBy      uuid.UUID
}

// ScheduleCapacityAndEmit schedules an operation on a work center using finite
// capacity planning and emits a capacity_schedule.created event.
func (r *WorkOrderRepository) ScheduleCapacityAndEmit(ctx context.Context, scope []uuid.UUID, in CapacityPlanInput, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateCapacityScheduleRow, time.Time, time.Time, error) {
	var out manufacturingdb.CreateCapacityScheduleRow
	var start, end time.Time
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		wc, e := q.GetWorkCenterByID(ctx, in.WorkCenterID)
		if e != nil {
			return httpx.MapDBError(e, "work center tidak ditemukan")
		}
		if !wc.IsActive {
			return httpx.Unprocessable("WORK_CENTER_INACTIVE", "work center tidak aktif")
		}
		earliestTs := pgtype.Timestamptz{Time: in.EarliestStart, Valid: true}
		rows, e := q.ListBusyCapacityWindows(ctx, manufacturingdb.ListBusyCapacityWindowsParams{
			WorkCenterID: in.WorkCenterID, EndTime: earliestTs,
		})
		if e != nil {
			return e
		}
		busy := make([]CapacityWindow, 0, len(rows))
		for _, b := range rows {
			if b.StartTime.Valid && b.EndTime.Valid {
				busy = append(busy, CapacityWindow{Start: b.StartTime.Time, End: b.EndTime.Time})
			}
		}
		start, end, e = PlanFiniteCapacity(in.EarliestStart, platform.NumericToRat(wc.CapacityHoursPerDay), in.RequiredHours, busy)
		if e != nil {
			return e
		}
		reqNum, e := platform.RatToNumeric(in.RequiredHours, 4)
		if e != nil {
			return e
		}
		created, e := q.CreateCapacitySchedule(ctx, manufacturingdb.CreateCapacityScheduleParams{
			OrganizationID: in.OrganizationID,
			WorkCenterID:   in.WorkCenterID,
			WorkOrderID:    in.WorkOrderID,
			OperationName:  in.OperationName,
			StepNo:         in.StepNo,
			StartTime:      pgtype.Timestamptz{Time: start, Valid: true},
			EndTime:        pgtype.Timestamptz{Time: end, Valid: true},
			RequiredHours:  reqNum,
			Sequence:       in.Sequence,
			CreatedBy:      in.CreatedBy,
		})
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"scheduleId": created.ID.String(), "workCenterId": in.WorkCenterID.String(),
			"operationName": in.OperationName, "startTime": start.UTC().Format(time.RFC3339),
			"endTime": end.UTC().Format(time.RFC3339), "requiredHours": platform.FormatNumeric(reqNum, 4),
		})
		ev.AggregateID = created.ID
		ev.Payload = payload
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = created
		return nil
	})
	return out, start, end, err
}

// ListCapacitySchedulesWithCount lists planned capacity schedule rows for a work center.
func (r *WorkOrderRepository) ListCapacitySchedulesWithCount(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.ListCapacitySchedulesParams) ([]manufacturingdb.ListCapacitySchedulesRow, int64, error) {
	var rows []manufacturingdb.ListCapacitySchedulesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListCapacitySchedules(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountCapacitySchedules(ctx, arg.WorkCenterID)
		return e
	})
	return rows, total, err
}
