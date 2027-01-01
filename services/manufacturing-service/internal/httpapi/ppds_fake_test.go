package httpapi

import (
	"context"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (f *fakeMfgStore) CreateMTOWorkOrderAndEmit(_ context.Context, _ []uuid.UUID, arg manufacturingdb.CreateMTOWorkOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateMTOWorkOrderRow, error) {
	id := uuid.New()
	f.mto[id] = manufacturingdb.GetMTOWorkOrderRow{
		ID: id, OrganizationID: arg.OrganizationID, WoNo: arg.WoNo, ProductItemID: arg.ProductItemID,
		BomID: arg.BomID, PlannedQty: arg.PlannedQty, ProducedQty: mustZeroNum(), Status: "Planned",
		SalesOrderRef: arg.SalesOrderRef, OrderType: "MTO", SalesOrderID: arg.SalesOrderID,
		SalesOrderLineID: arg.SalesOrderLineID, PeggedCustomerID: arg.PeggedCustomerID,
		Backflush: arg.Backflush, RowVersion: 1,
	}
	f.outbox = append(f.outbox, ev)
	return manufacturingdb.CreateMTOWorkOrderRow{ID: id, Status: "Planned", RowVersion: 1}, nil
}

func (f *fakeMfgStore) GetMTO(_ context.Context, _ []uuid.UUID, id uuid.UUID) (manufacturingdb.GetMTOWorkOrderRow, error) {
	row, ok := f.mto[id]
	if !ok {
		return manufacturingdb.GetMTOWorkOrderRow{}, httpx.NotFound("work order tidak ditemukan")
	}
	return row, nil
}

func (f *fakeMfgStore) ScheduleWorkOrderAndEmit(_ context.Context, _ []uuid.UUID, arg manufacturingdb.ScheduleWorkOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.ScheduleWorkOrderRow, error) {
	row, ok := f.mto[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion {
		return manufacturingdb.ScheduleWorkOrderRow{}, httpx.Conflict("VERSION_CONFLICT", "work order tidak ditemukan atau rowVersion tidak cocok")
	}
	row.ScheduledStart = arg.ScheduledStart
	row.ScheduledEnd = arg.ScheduledEnd
	row.RowVersion++
	f.mto[arg.ID] = row
	f.outbox = append(f.outbox, ev)
	return manufacturingdb.ScheduleWorkOrderRow{
		ID: row.ID, ScheduledStart: row.ScheduledStart, ScheduledEnd: row.ScheduledEnd, RowVersion: row.RowVersion,
	}, nil
}

func (f *fakeMfgStore) CreateCoProductAndEmit(_ context.Context, _ []uuid.UUID, arg manufacturingdb.CreateBomCoProductParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateBomCoProductRow, error) {
	total := new(big.Rat)
	for _, c := range f.coProducts {
		if c.BomID == arg.BomID {
			total.Add(total, platform.NumericToRat(c.CostSharePct))
		}
	}
	for _, c := range f.coProducts {
		if c.BomID == arg.BomID && c.ItemID == arg.ItemID && c.CoProductType == arg.CoProductType {
			return manufacturingdb.CreateBomCoProductRow{}, httpx.Conflict("DUPLICATE_RESOURCE", "co-product sudah ada")
		}
	}
	add := platform.NumericToRat(arg.CostSharePct)
	if new(big.Rat).Add(total, add).Cmp(big.NewRat(100, 1)) > 0 {
		return manufacturingdb.CreateBomCoProductRow{}, httpx.Unprocessable("CO_PRODUCT_SHARE_EXCEEDED", "total costSharePct co-product tidak boleh melebihi 100")
	}
	id := uuid.New()
	f.coProducts[id] = manufacturingdb.ListBomCoProductsRow{
		ID: id, OrganizationID: arg.OrganizationID, BomID: arg.BomID, ItemID: arg.ItemID,
		CoProductType: arg.CoProductType, Quantity: arg.Quantity, Uom: arg.Uom,
		CostSharePct: arg.CostSharePct, RowVersion: 1,
	}
	f.outbox = append(f.outbox, ev)
	return manufacturingdb.CreateBomCoProductRow{ID: id, RowVersion: 1}, nil
}

func (f *fakeMfgStore) ListCoProducts(_ context.Context, _ []uuid.UUID, bomID uuid.UUID) ([]manufacturingdb.ListBomCoProductsRow, error) {
	out := make([]manufacturingdb.ListBomCoProductsRow, 0)
	for _, c := range f.coProducts {
		if c.BomID == bomID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeMfgStore) CreateRepetitiveOrderAndEmit(_ context.Context, _ []uuid.UUID, arg manufacturingdb.CreateRepetitiveOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateRepetitiveOrderRow, error) {
	id := uuid.New()
	f.reps[id] = manufacturingdb.GetRepetitiveOrderRow{
		ID: id, OrganizationID: arg.OrganizationID, RepNo: arg.RepNo, ProductItemID: arg.ProductItemID,
		BomID: arg.BomID, WorkCenterID: arg.WorkCenterID, PlannedQty: arg.PlannedQty,
		ProducedQty: mustZeroNum(), Backflush: arg.Backflush, StartDate: arg.StartDate,
		EndDate: arg.EndDate, Status: "Planned", CorrelationID: arg.CorrelationID, RowVersion: 1,
	}
	f.outbox = append(f.outbox, ev)
	return manufacturingdb.CreateRepetitiveOrderRow{ID: id, Status: "Planned", RowVersion: 1}, nil
}

func (f *fakeMfgStore) GetRepetitiveOrder(_ context.Context, _ []uuid.UUID, id uuid.UUID) (manufacturingdb.GetRepetitiveOrderRow, error) {
	row, ok := f.reps[id]
	if !ok {
		return manufacturingdb.GetRepetitiveOrderRow{}, httpx.NotFound("repetitive order tidak ditemukan")
	}
	return row, nil
}

func (f *fakeMfgStore) ListRepetitiveOrdersWithCount(_ context.Context, _ []uuid.UUID, arg manufacturingdb.ListRepetitiveOrdersParams) ([]manufacturingdb.ListRepetitiveOrdersRow, int64, error) {
	out := make([]manufacturingdb.ListRepetitiveOrdersRow, 0)
	for _, r := range f.reps {
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		out = append(out, manufacturingdb.ListRepetitiveOrdersRow{
			ID: r.ID, OrganizationID: r.OrganizationID, RepNo: r.RepNo, ProductItemID: r.ProductItemID,
			BomID: r.BomID, WorkCenterID: r.WorkCenterID, PlannedQty: r.PlannedQty, ProducedQty: r.ProducedQty,
			Backflush: r.Backflush, StartDate: r.StartDate, EndDate: r.EndDate, Status: r.Status,
			CorrelationID: r.CorrelationID, RowVersion: r.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakeMfgStore) BackflushRepetitiveOrderAndEmit(_ context.Context, _ []uuid.UUID, arg manufacturingdb.BackflushRepetitiveOrderParams, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.BackflushRepetitiveOrderRow, error) {
	row, ok := f.reps[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion || row.Status == "Completed" || row.Status == "Cancelled" {
		return manufacturingdb.BackflushRepetitiveOrderRow{}, httpx.Conflict("VERSION_CONFLICT", "repetitive order tidak dapat di-backflush")
	}
	produced := platform.NumericToRat(row.ProducedQty)
	qty := platform.NumericToRat(arg.Qty)
	planned := platform.NumericToRat(row.PlannedQty)
	next := new(big.Rat).Add(produced, qty)
	if next.Cmp(planned) > 0 {
		return manufacturingdb.BackflushRepetitiveOrderRow{}, httpx.Conflict("VERSION_CONFLICT", "qty melebihi plannedQty")
	}
	num, _ := platform.RatToNumeric(next, 4)
	row.ProducedQty = num
	if next.Cmp(planned) >= 0 {
		row.Status = "Completed"
	} else {
		row.Status = "InProduction"
	}
	row.RowVersion++
	f.reps[arg.ID] = row
	f.outbox = append(f.outbox, ev)
	return manufacturingdb.BackflushRepetitiveOrderRow{
		ID: row.ID, ProducedQty: row.ProducedQty, Status: row.Status, RowVersion: row.RowVersion,
	}, nil
}

func (f *fakeMfgStore) ScheduleCapacityAndEmit(_ context.Context, _ []uuid.UUID, in repository.CapacityPlanInput, ev manufacturingdb.InsertOutboxParams) (manufacturingdb.CreateCapacityScheduleRow, time.Time, time.Time, error) {
	wc, ok := f.workCenters[in.WorkCenterID]
	if !ok {
		return manufacturingdb.CreateCapacityScheduleRow{}, time.Time{}, time.Time{}, httpx.NotFound("work center tidak ditemukan")
	}
	busy := make([]repository.CapacityWindow, 0)
	for _, s := range f.schedules {
		if s.WorkCenterID == in.WorkCenterID {
			busy = append(busy, repository.CapacityWindow{Start: s.StartTime.Time, End: s.EndTime.Time})
		}
	}
	start, end, err := repository.PlanFiniteCapacity(in.EarliestStart, platform.NumericToRat(wc.CapacityHoursPerDay), in.RequiredHours, busy)
	if err != nil {
		return manufacturingdb.CreateCapacityScheduleRow{}, time.Time{}, time.Time{}, err
	}
	reqNum, _ := platform.RatToNumeric(in.RequiredHours, 4)
	id := uuid.New()
	f.schedules = append(f.schedules, manufacturingdb.ListCapacitySchedulesRow{
		ID: id, OrganizationID: in.OrganizationID, WorkCenterID: in.WorkCenterID, WorkOrderID: in.WorkOrderID,
		OperationName: in.OperationName, StepNo: in.StepNo,
		StartTime:     pgtype.Timestamptz{Time: start, Valid: true},
		EndTime:       pgtype.Timestamptz{Time: end, Valid: true},
		RequiredHours: reqNum, Sequence: in.Sequence, RowVersion: 1,
	})
	f.outbox = append(f.outbox, ev)
	return manufacturingdb.CreateCapacityScheduleRow{ID: id, RowVersion: 1}, start, end, nil
}

func (f *fakeMfgStore) ListCapacitySchedulesWithCount(_ context.Context, _ []uuid.UUID, arg manufacturingdb.ListCapacitySchedulesParams) ([]manufacturingdb.ListCapacitySchedulesRow, int64, error) {
	out := make([]manufacturingdb.ListCapacitySchedulesRow, 0)
	for _, s := range f.schedules {
		if s.WorkCenterID == arg.WorkCenterID {
			out = append(out, s)
		}
	}
	return out, int64(len(out)), nil
}

func mustZeroNum() pgtype.Numeric {
	n, _ := platform.ParseNumeric("0")
	return n
}
