package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type fakeInvStore struct {
	warehouses map[uuid.UUID]inventorydb.ListWarehousesRow
	balances   map[string]inventorydb.ListStockBalancesRow
	movements  []inventorydb.ListStockMovementsRow
	res        map[uuid.UUID]inventorydb.GetReservationRow
	counts     map[uuid.UUID]repository.PhysicalCountDetail
	bins       []inventorydb.ListStorageBinsRow
	batches    []inventorydb.ListStockBatchesRow
	plans      []inventorydb.ListInspectionPlansRow
	lots       map[uuid.UUID]inventorydb.ListInspectionLotsRow
	outbox     []inventorydb.InsertOutboxParams

	hus       map[uuid.UUID]inventorydb.GetHandlingUnitRow
	serials   map[uuid.UUID]inventorydb.GetSerialNumberRow
	waves     map[uuid.UUID]inventorydb.GetPickWaveRow
	waveLines map[uuid.UUID][]inventorydb.ListPickWaveLinesRow
	specials  map[uuid.UUID]inventorydb.GetSpecialStockBalanceRow
	certs     map[uuid.UUID]inventorydb.GetQMCertificateRow
	capas     map[uuid.UUID]inventorydb.GetCAPANotificationRow
}

func newFakeInvStore() *fakeInvStore {
	return &fakeInvStore{
		warehouses: make(map[uuid.UUID]inventorydb.ListWarehousesRow),
		balances:   make(map[string]inventorydb.ListStockBalancesRow),
		res:        make(map[uuid.UUID]inventorydb.GetReservationRow),
		counts:     make(map[uuid.UUID]repository.PhysicalCountDetail),
		lots:       make(map[uuid.UUID]inventorydb.ListInspectionLotsRow),
	}
}

func balKey(wh, item uuid.UUID) string { return wh.String() + ":" + item.String() }

func (f *fakeInvStore) CreateWarehouse(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateWarehouseParams) (inventorydb.CreateWarehouseRow, error) {
	id := uuid.New()
	f.warehouses[id] = inventorydb.ListWarehousesRow{
		ID:                id,
		OrganizationID:    arg.OrganizationID,
		Code:              arg.Code,
		Name:              arg.Name,
		OrganizationRefID: arg.OrganizationRefID,
		RowVersion:        1,
	}
	return inventorydb.CreateWarehouseRow{
		ID:                id,
		Code:              arg.Code,
		Name:              arg.Name,
		OrganizationRefID: arg.OrganizationRefID,
		RowVersion:        1,
	}, nil
}

func (f *fakeInvStore) ListWarehousesWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListWarehousesParams) ([]inventorydb.ListWarehousesRow, int64, error) {
	out := make([]inventorydb.ListWarehousesRow, 0, len(f.warehouses))
	for _, w := range f.warehouses {
		out = append(out, w)
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) ListStockBalancesWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListStockBalancesParams) ([]inventorydb.ListStockBalancesRow, int64, error) {
	out := make([]inventorydb.ListStockBalancesRow, 0, len(f.balances))
	for _, b := range f.balances {
		if arg.WarehouseID != nil && b.WarehouseID != *arg.WarehouseID {
			continue
		}
		if arg.ItemID != nil && b.ItemID != *arg.ItemID {
			continue
		}
		out = append(out, b)
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) ListStockMovementsWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListStockMovementsParams) ([]inventorydb.ListStockMovementsRow, int64, error) {
	return f.movements, int64(len(f.movements)), nil
}

func (f *fakeInvStore) RecordStockMovement(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateStockMovementParams, unitCost pgtype.Numeric) (inventorydb.CreateStockMovementRow, error) {
	k := balKey(arg.WarehouseID, arg.ItemID)
	qtyRat := platform.NumericToRat(arg.Quantity)
	bal, ok := f.balances[k]
	if !ok {
		zero, _ := platform.ParseNumeric("0")
		bal = inventorydb.ListStockBalancesRow{
			ID: uuid.New(), OrganizationID: arg.OrganizationID, WarehouseID: arg.WarehouseID, ItemID: arg.ItemID,
			OnHandQty: zero, ReservedQty: zero, AvailableQty: zero, AvgCost: zero, RowVersion: 1,
		}
	}
	onHand := platform.NumericToRat(bal.OnHandQty)
	resQty := platform.NumericToRat(bal.ReservedQty)
	if arg.MovementType == "Receipt" {
		onHand = new(big.Rat).Add(onHand, qtyRat)
		if c := platform.NumericToRat(unitCost); c != nil && c.Sign() > 0 {
			bal.AvgCost = unitCost
		}
	} else if arg.MovementType == "Issue" {
		avail := new(big.Rat).Sub(onHand, resQty)
		need := new(big.Rat).Abs(qtyRat)
		if avail.Cmp(need) < 0 {
			return inventorydb.CreateStockMovementRow{}, repository.ErrInsufficientStock
		}
		onHand = new(big.Rat).Sub(onHand, need)
		arg.Quantity, _ = platform.RatToNumeric(new(big.Rat).Neg(need), 4)
	}
	bal.OnHandQty, _ = platform.RatToNumeric(onHand, 4)
	bal.AvailableQty, _ = platform.RatToNumeric(new(big.Rat).Sub(onHand, resQty), 4)
	f.balances[k] = bal
	id := uuid.New()
	f.movements = append(f.movements, inventorydb.ListStockMovementsRow{
		ID: id, OrganizationID: arg.OrganizationID, MovementDate: arg.MovementDate,
		WarehouseID: arg.WarehouseID, ItemID: arg.ItemID, MovementType: arg.MovementType,
		Quantity: arg.Quantity, SourceDocumentRef: arg.SourceDocumentRef, CorrelationID: arg.CorrelationID, RowVersion: 1,
	})
	return inventorydb.CreateStockMovementRow{ID: id, MovementDate: arg.MovementDate, RowVersion: 1}, nil
}

func (f *fakeInvStore) CreateReservationAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateReservationParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateReservationRow, error) {
	k := balKey(arg.WarehouseID, arg.ItemID)
	bal, ok := f.balances[k]
	if !ok {
		return inventorydb.CreateReservationRow{}, repository.ErrInsufficientStock
	}
	need := platform.NumericToRat(arg.ReservedQty)
	avail := platform.NumericToRat(bal.AvailableQty)
	if avail.Cmp(need) < 0 {
		return inventorydb.CreateReservationRow{}, repository.ErrInsufficientStock
	}
	onHand := platform.NumericToRat(bal.OnHandQty)
	newRes := new(big.Rat).Add(platform.NumericToRat(bal.ReservedQty), need)
	bal.ReservedQty, _ = platform.RatToNumeric(newRes, 4)
	bal.AvailableQty, _ = platform.RatToNumeric(new(big.Rat).Sub(onHand, newRes), 4)
	f.balances[k] = bal

	id := uuid.New()
	f.res[id] = inventorydb.GetReservationRow{
		ID: id, OrganizationID: arg.OrganizationID, ItemID: arg.ItemID, WarehouseID: arg.WarehouseID,
		ReservedQty: arg.ReservedQty, SalesOrderRef: arg.SalesOrderRef, Status: "Reserved", RowVersion: 1,
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreateReservationRow{ID: id, Status: "Reserved", RowVersion: 1}, nil
}

func (f *fakeInvStore) IssueAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.IssueReservationParams, corrID uuid.UUID, moveDate pgtype.Date, ev inventorydb.InsertOutboxParams) (int32, int64, error) {
	r, ok := f.res[arg.ID]
	if !ok || r.Status != "Reserved" || r.RowVersion != arg.RowVersion {
		return 0, 0, nil
	}
	r.Status = "Consumed"
	r.RowVersion++
	f.res[arg.ID] = r
	k := balKey(r.WarehouseID, r.ItemID)
	bal := f.balances[k]
	qty := platform.NumericToRat(r.ReservedQty)
	onHand := new(big.Rat).Sub(platform.NumericToRat(bal.OnHandQty), qty)
	resQty := new(big.Rat).Sub(platform.NumericToRat(bal.ReservedQty), qty)
	bal.OnHandQty, _ = platform.RatToNumeric(onHand, 4)
	bal.ReservedQty, _ = platform.RatToNumeric(resQty, 4)
	bal.AvailableQty, _ = platform.RatToNumeric(new(big.Rat).Sub(onHand, resQty), 4)
	f.balances[k] = bal
	negQty, _ := platform.RatToNumeric(new(big.Rat).Neg(qty), 4)
	f.movements = append(f.movements, inventorydb.ListStockMovementsRow{
		ID: uuid.New(), OrganizationID: r.OrganizationID, MovementDate: moveDate,
		WarehouseID: r.WarehouseID, ItemID: r.ItemID, MovementType: "Issue", Quantity: negQty, CorrelationID: corrID, RowVersion: 1,
	})
	f.outbox = append(f.outbox, ev)
	return r.RowVersion, 1, nil
}

func (f *fakeInvStore) ReleaseReservation(_ context.Context, _ []uuid.UUID, arg inventorydb.ReleaseReservationParams) (int32, int64, error) {
	r, ok := f.res[arg.ID]
	if !ok || r.Status != "Reserved" || r.RowVersion != arg.RowVersion {
		return 0, 0, nil
	}
	r.Status = "Released"
	r.RowVersion++
	f.res[arg.ID] = r
	return r.RowVersion, 1, nil
}

func (f *fakeInvStore) GetByID(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetReservationRow, error) {
	r, ok := f.res[id]
	if !ok {
		return inventorydb.GetReservationRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeInvStore) ListWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListReservationsParams) ([]inventorydb.ListReservationsRow, int64, error) {
	out := make([]inventorydb.ListReservationsRow, 0, len(f.res))
	for _, r := range f.res {
		out = append(out, inventorydb.ListReservationsRow{
			ID: r.ID, OrganizationID: r.OrganizationID, ItemID: r.ItemID, WarehouseID: r.WarehouseID,
			ReservedQty: r.ReservedQty, SalesOrderRef: r.SalesOrderRef, Status: r.Status, RowVersion: r.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) CreatePhysicalCountSnapshot(_ context.Context, _ []uuid.UUID, arg inventorydb.CreatePhysicalCountParams, explicit []uuid.UUID) (repository.PhysicalCountDetail, error) {
	id := uuid.New()
	zeroNum, _ := platform.ParseNumeric("0")
	lines := make([]inventorydb.ListPhysicalCountLinesRow, 0)
	seen := map[uuid.UUID]bool{}
	for _, b := range f.balances {
		if b.WarehouseID != arg.WarehouseID {
			continue
		}
		seen[b.ItemID] = true
		lines = append(lines, inventorydb.ListPhysicalCountLinesRow{
			ID: uuid.New(), OrganizationID: arg.OrganizationID, PhysicalCountID: id,
			ItemID: b.ItemID, SystemQty: b.OnHandQty, CountedQty: b.OnHandQty, VarianceQty: zeroNum, RowVersion: 1,
		})
	}
	for _, itemID := range explicit {
		if seen[itemID] {
			continue
		}
		lines = append(lines, inventorydb.ListPhysicalCountLinesRow{
			ID: uuid.New(), OrganizationID: arg.OrganizationID, PhysicalCountID: id,
			ItemID: itemID, SystemQty: zeroNum, CountedQty: zeroNum, VarianceQty: zeroNum, RowVersion: 1,
		})
	}
	detail := repository.PhysicalCountDetail{
		Header: inventorydb.GetPhysicalCountRow{
			ID: id, OrganizationID: arg.OrganizationID, CountNo: arg.CountNo, WarehouseID: arg.WarehouseID,
			CountDate: arg.CountDate, Status: "Draft", Notes: arg.Notes, CreatedBy: arg.CreatedBy, RowVersion: 1,
		},
		Lines: lines,
	}
	f.counts[id] = detail
	return detail, nil
}

func (f *fakeInvStore) ListPhysicalCountsWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListPhysicalCountsParams) ([]inventorydb.ListPhysicalCountsRow, int64, error) {
	out := make([]inventorydb.ListPhysicalCountsRow, 0, len(f.counts))
	for _, d := range f.counts {
		if arg.Status != nil && d.Header.Status != *arg.Status {
			continue
		}
		out = append(out, inventorydb.ListPhysicalCountsRow{
			ID: d.Header.ID, OrganizationID: d.Header.OrganizationID, CountNo: d.Header.CountNo,
			WarehouseID: d.Header.WarehouseID, CountDate: d.Header.CountDate, Status: d.Header.Status,
			Notes: d.Header.Notes, RowVersion: d.Header.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) GetPhysicalCountDetail(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.PhysicalCountDetail, error) {
	d, ok := f.counts[id]
	if !ok {
		return repository.PhysicalCountDetail{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeInvStore) UpdatePhysicalCountLines(_ context.Context, _ []uuid.UUID, countID, _ uuid.UUID, updates []repository.PhysicalCountLineUpdate) (repository.PhysicalCountDetail, error) {
	d, ok := f.counts[countID]
	if !ok {
		return repository.PhysicalCountDetail{}, pgx.ErrNoRows
	}
	if d.Header.Status == "Posted" {
		return repository.PhysicalCountDetail{}, repository.ErrPhysicalCountAlreadyPosted
	}
	for _, u := range updates {
		found := false
		for i := range d.Lines {
			if d.Lines[i].ItemID == u.ItemID {
				sys := platform.NumericToRat(d.Lines[i].SystemQty)
				cnt := platform.NumericToRat(u.CountedQty)
				d.Lines[i].CountedQty = u.CountedQty
				d.Lines[i].VarianceQty, _ = platform.RatToNumeric(new(big.Rat).Sub(cnt, sys), 4)
				found = true
			}
		}
		if !found {
			zeroNum, _ := platform.ParseNumeric("0")
			d.Lines = append(d.Lines, inventorydb.ListPhysicalCountLinesRow{
				ID: uuid.New(), OrganizationID: d.Header.OrganizationID, PhysicalCountID: countID,
				ItemID: u.ItemID, SystemQty: zeroNum, CountedQty: u.CountedQty, VarianceQty: u.CountedQty, RowVersion: 1,
			})
		}
	}
	d.Header.Status = "Counted"
	d.Header.RowVersion++
	f.counts[countID] = d
	return d, nil
}

func (f *fakeInvStore) PostPhysicalCount(_ context.Context, _ []uuid.UUID, countID, actor, corrID uuid.UUID) (repository.PhysicalCountDetail, error) {
	d, ok := f.counts[countID]
	if !ok {
		return repository.PhysicalCountDetail{}, pgx.ErrNoRows
	}
	if d.Header.Status == "Posted" {
		return repository.PhysicalCountDetail{}, repository.ErrPhysicalCountAlreadyPosted
	}
	zeroCost, _ := platform.ParseNumeric("0")
	for _, l := range d.Lines {
		v := platform.NumericToRat(l.VarianceQty)
		if v == nil || v.Sign() == 0 {
			continue
		}
		mType := "Receipt"
		if v.Sign() < 0 {
			mType = "Issue"
		}
		if _, err := f.RecordStockMovement(context.Background(), nil, inventorydb.CreateStockMovementParams{
			OrganizationID: d.Header.OrganizationID, MovementDate: d.Header.CountDate,
			WarehouseID: d.Header.WarehouseID, ItemID: l.ItemID, MovementType: mType,
			Quantity: l.VarianceQty, CorrelationID: corrID, CreatedBy: actor,
		}, zeroCost); err != nil {
			return repository.PhysicalCountDetail{}, err
		}
	}
	d.Header.Status = "Posted"
	d.Header.RowVersion++
	f.counts[countID] = d
	f.outbox = append(f.outbox, inventorydb.InsertOutboxParams{
		AggregateType: "PhysicalCount", AggregateID: d.Header.ID, EventType: "inventory.stock_opname.posted",
	})
	return d, nil
}

func (f *fakeInvStore) CreateStorageBin(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateStorageBinParams) (inventorydb.CreateStorageBinRow, error) {
	id := uuid.New()
	f.bins = append(f.bins, inventorydb.ListStorageBinsRow{
		ID: id, OrganizationID: arg.OrganizationID, WarehouseID: arg.WarehouseID, Code: arg.Code,
		Zone: arg.Zone, Aisle: arg.Aisle, Rack: arg.Rack, BinLevel: arg.BinLevel, MaxCapacity: arg.MaxCapacity, IsActive: arg.IsActive, RowVersion: 1,
	})
	return inventorydb.CreateStorageBinRow{
		ID: id, WarehouseID: arg.WarehouseID, Code: arg.Code, Zone: arg.Zone, Aisle: arg.Aisle, Rack: arg.Rack,
		BinLevel: arg.BinLevel, MaxCapacity: arg.MaxCapacity, IsActive: arg.IsActive, RowVersion: 1,
	}, nil
}

func (f *fakeInvStore) ListStorageBinsWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListStorageBinsParams) ([]inventorydb.ListStorageBinsRow, int64, error) {
	return f.bins, int64(len(f.bins)), nil
}

func (f *fakeInvStore) CreateStockBatch(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateStockBatchParams) (inventorydb.CreateStockBatchRow, error) {
	id := uuid.New()
	f.batches = append(f.batches, inventorydb.ListStockBatchesRow{
		ID: id, OrganizationID: arg.OrganizationID, WarehouseID: arg.WarehouseID, StorageBinID: arg.StorageBinID,
		ItemID: arg.ItemID, BatchNo: arg.BatchNo, SerialNo: arg.SerialNo, ManufactureDate: arg.ManufactureDate,
		ExpiryDate: arg.ExpiryDate, OnHandQty: arg.OnHandQty, QuarantineQty: arg.QuarantineQty, Status: arg.Status, RowVersion: 1,
	})
	return inventorydb.CreateStockBatchRow{
		ID: id, WarehouseID: arg.WarehouseID, StorageBinID: arg.StorageBinID, ItemID: arg.ItemID, BatchNo: arg.BatchNo,
		ManufactureDate: arg.ManufactureDate, ExpiryDate: arg.ExpiryDate, OnHandQty: arg.OnHandQty, QuarantineQty: arg.QuarantineQty,
		Status: arg.Status, RowVersion: 1,
	}, nil
}

func (f *fakeInvStore) ListStockBatchesWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListStockBatchesParams) ([]inventorydb.ListStockBatchesRow, int64, error) {
	return f.batches, int64(len(f.batches)), nil
}

func (f *fakeInvStore) BuildPickPlan(_ context.Context, _ []uuid.UUID, _, whID, itemID uuid.UUID, strategy string, required pgtype.Numeric) (repository.PickPlanResult, error) {
	cands := make([]inventorydb.ListPickableBatchesFEFORow, 0)
	for _, b := range f.batches {
		if b.WarehouseID == whID && b.ItemID == itemID && b.Status == "Unrestricted" {
			cands = append(cands, inventorydb.ListPickableBatchesFEFORow{
				ID: b.ID, WarehouseID: b.WarehouseID, StorageBinID: b.StorageBinID,
				ItemID: b.ItemID, BatchNo: b.BatchNo, ExpiryDate: b.ExpiryDate, OnHandQty: b.OnHandQty,
			})
		}
	}
	return repository.AllocatePickPlan(strategy, required, cands)
}

func (f *fakeInvStore) CreateInspectionPlan(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateInspectionPlanParams) (inventorydb.CreateInspectionPlanRow, error) {
	id := uuid.New()
	f.plans = append(f.plans, inventorydb.ListInspectionPlansRow{
		ID: id, OrganizationID: arg.OrganizationID, Code: arg.Code, ItemID: arg.ItemID,
		InspectionStage: arg.InspectionStage, CheckCriteria: arg.CheckCriteria, SampleSizePct: arg.SampleSizePct, IsActive: arg.IsActive, RowVersion: 1,
	})
	return inventorydb.CreateInspectionPlanRow{
		ID: id, Code: arg.Code, ItemID: arg.ItemID, InspectionStage: arg.InspectionStage,
		CheckCriteria: arg.CheckCriteria, SampleSizePct: arg.SampleSizePct, IsActive: arg.IsActive, RowVersion: 1,
	}, nil
}

func (f *fakeInvStore) ListInspectionPlansWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListInspectionPlansParams) ([]inventorydb.ListInspectionPlansRow, int64, error) {
	return f.plans, int64(len(f.plans)), nil
}

func (f *fakeInvStore) CreateInspectionLot(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateInspectionLotParams) (inventorydb.CreateInspectionLotRow, error) {
	id := uuid.New()
	zero, _ := platform.ParseNumeric("0")
	f.lots[id] = inventorydb.ListInspectionLotsRow{
		ID: id, OrganizationID: arg.OrganizationID, LotNo: arg.LotNo, InspectionPlanID: arg.InspectionPlanID,
		WarehouseID: arg.WarehouseID, ItemID: arg.ItemID, BatchID: arg.BatchID, SourceDocumentRef: arg.SourceDocumentRef,
		InspectedQty: arg.InspectedQty, PassedQty: zero, RejectedQty: zero, Status: "Open", UsageDecision: "Pending", RowVersion: 1,
	}
	return inventorydb.CreateInspectionLotRow{
		ID: id, LotNo: arg.LotNo, InspectionPlanID: arg.InspectionPlanID, WarehouseID: arg.WarehouseID,
		ItemID: arg.ItemID, BatchID: arg.BatchID, SourceDocumentRef: arg.SourceDocumentRef,
		InspectedQty: arg.InspectedQty, PassedQty: zero, RejectedQty: zero, Status: "Open", UsageDecision: "Pending", RowVersion: 1,
	}, nil
}

func (f *fakeInvStore) ListInspectionLotsWithCount(_ context.Context, _ []uuid.UUID, _ inventorydb.ListInspectionLotsParams) ([]inventorydb.ListInspectionLotsRow, int64, error) {
	out := make([]inventorydb.ListInspectionLotsRow, 0, len(f.lots))
	for _, l := range f.lots {
		out = append(out, l)
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) DecideInspectionLot(_ context.Context, _ []uuid.UUID, lotID, _, corrID uuid.UUID, decision string, passedQty, rejectedQty pgtype.Numeric, capaNotes *string) (inventorydb.RecordInspectionDecisionRow, error) {
	l, ok := f.lots[lotID]
	if !ok {
		return inventorydb.RecordInspectionDecisionRow{}, pgx.ErrNoRows
	}
	if l.UsageDecision != "Pending" {
		return inventorydb.RecordInspectionDecisionRow{}, repository.ErrInspectionAlreadyDecided
	}
	insp := platform.NumericToRat(l.InspectedQty)
	pass := platform.NumericToRat(passedQty)
	rej := platform.NumericToRat(rejectedQty)
	if new(big.Rat).Add(pass, rej).Cmp(insp) != 0 {
		return inventorydb.RecordInspectionDecisionRow{}, repository.ErrInspectionQtyMismatch
	}
	st := "Accepted"
	if pass.Sign() == 0 {
		st = "Rejected"
	} else if rej.Sign() > 0 {
		st = "Partial"
	}
	l.PassedQty = passedQty
	l.RejectedQty = rejectedQty
	l.Status = st
	l.UsageDecision = decision
	l.CapaNotes = capaNotes
	l.RowVersion++
	f.lots[lotID] = l
	f.outbox = append(f.outbox, inventorydb.InsertOutboxParams{
		AggregateType: "InspectionLot", AggregateID: lotID, EventType: "inventory.qm.decision_recorded", CorrelationID: corrID,
	})
	return inventorydb.RecordInspectionDecisionRow{
		ID: l.ID, LotNo: l.LotNo, WarehouseID: l.WarehouseID, ItemID: l.ItemID, BatchID: l.BatchID,
		InspectedQty: l.InspectedQty, PassedQty: l.PassedQty, RejectedQty: l.RejectedQty,
		Status: l.Status, UsageDecision: l.UsageDecision, CapaNotes: l.CapaNotes, RowVersion: l.RowVersion,
	}, nil
}

func doInvReq(t *testing.T, handler http.Handler, method, path, orgID, userID, perms string, headers map[string]string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("X-Organization-Id", orgID)
	req.Header.Set("X-User-Id", userID)
	if perms != "" {
		req.Header.Set("X-Permissions", perms)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestInventoryBalanceMovementAndReservationFlow(t *testing.T) {
	store := newFakeInvStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	itemID := uuid.NewString()
	readPerm := "inventory:read"
	rwPerms := "inventory:read,inventory:write"

	// 1. RBAC rejection
	rec := doInvReq(t, handler, http.MethodPost, "/warehouses", orgID, userID, readPerm, nil, map[string]any{"code": "WH1", "name": "Gudang"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without inventory:write, got %d", rec.Code)
	}

	// 2. Create warehouse
	rec = doInvReq(t, handler, http.MethodPost, "/warehouses", orgID, userID, rwPerms, nil, map[string]any{"code": "WH-01", "name": "Gudang Utama"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create warehouse expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var wh warehouseDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &wh)

	// 3. Reserving with 0 available stock fails with 422 INSUFFICIENT_STOCK
	resBody := map[string]any{"itemId": itemID, "warehouseId": wh.ID, "reservedQty": "5"}
	rec = doInvReq(t, handler, http.MethodPost, "/reservations", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "r-fail"}, resBody)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 INSUFFICIENT_STOCK, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Receive 20 units via POST /stock-movements -> list balances shows available 20.0000
	movBody := map[string]any{"warehouseId": wh.ID, "itemId": itemID, "movementType": "Receipt", "quantity": "20", "unitCost": "150"}
	rec = doInvReq(t, handler, http.MethodPost, "/stock-movements", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "m-in"}, movBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("receipt movement expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	rec = doInvReq(t, handler, http.MethodGet, "/stock-balances?warehouseId="+wh.ID, orgID, userID, readPerm, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list balances expected 200, got %d", rec.Code)
	}

	// 5. Reserve 5 -> Issue 5 -> balance drops to onHand=15, reserved=0, movements count = 2
	rec = doInvReq(t, handler, http.MethodPost, "/reservations", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "r-ok"}, resBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create reservation expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var res reservationDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &res)

	rec = doInvReq(t, handler, http.MethodPost, "/reservations/"+res.ID+"/issue", orgID, userID, rwPerms, map[string]string{"If-Match": "1"}, map[string]any{"amount": "750.0000"})
	if rec.Code != http.StatusOK {
		t.Fatalf("issue reservation expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if len(store.movements) != 2 || len(store.outbox) != 2 || store.outbox[1].EventType != "inventory.goods.issued" {
		t.Fatalf("expected 2 movements and 2 outbox events, got mov=%d outbox=%+v", len(store.movements), store.outbox)
	}

	// 6. Release workflow on a second reservation
	rec = doInvReq(t, handler, http.MethodPost, "/reservations", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "r-rel"}, resBody)
	var res2 reservationDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &res2)
	rec = doInvReq(t, handler, http.MethodPost, "/reservations/"+res2.ID+"/release", orgID, userID, rwPerms, map[string]string{"If-Match": "1"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("release expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
}
