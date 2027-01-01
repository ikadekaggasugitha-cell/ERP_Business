package httpapi

import (
	"context"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (f *fakeInvStore) ensureLogisticsMaps() {
	if f.hus == nil {
		f.hus = make(map[uuid.UUID]inventorydb.GetHandlingUnitRow)
	}
	if f.serials == nil {
		f.serials = make(map[uuid.UUID]inventorydb.GetSerialNumberRow)
	}
	if f.waves == nil {
		f.waves = make(map[uuid.UUID]inventorydb.GetPickWaveRow)
	}
	if f.waveLines == nil {
		f.waveLines = make(map[uuid.UUID][]inventorydb.ListPickWaveLinesRow)
	}
	if f.specials == nil {
		f.specials = make(map[uuid.UUID]inventorydb.GetSpecialStockBalanceRow)
	}
	if f.certs == nil {
		f.certs = make(map[uuid.UUID]inventorydb.GetQMCertificateRow)
	}
	if f.capas == nil {
		f.capas = make(map[uuid.UUID]inventorydb.GetCAPANotificationRow)
	}
}

func (f *fakeInvStore) CreateHandlingUnitAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateHandlingUnitParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateHandlingUnitRow, error) {
	f.ensureLogisticsMaps()
	if arg.ParentHuID != nil {
		if _, ok := f.hus[*arg.ParentHuID]; !ok {
			return inventorydb.CreateHandlingUnitRow{}, pgx.ErrNoRows
		}
	}
	id := uuid.New()
	f.hus[id] = inventorydb.GetHandlingUnitRow{
		ID: id, OrganizationID: arg.OrganizationID, Sscc: arg.Sscc, HuType: arg.HuType,
		ParentHuID: arg.ParentHuID, WarehouseID: arg.WarehouseID, StorageBinID: arg.StorageBinID,
		ItemID: arg.ItemID, BatchID: arg.BatchID, Quantity: arg.Quantity, Status: arg.Status, RowVersion: 1,
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreateHandlingUnitRow{ID: id, RowVersion: 1}, nil
}

func (f *fakeInvStore) GetHandlingUnit(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetHandlingUnitRow, error) {
	f.ensureLogisticsMaps()
	r, ok := f.hus[id]
	if !ok {
		return inventorydb.GetHandlingUnitRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeInvStore) ListHandlingUnitsWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListHandlingUnitsParams) ([]inventorydb.ListHandlingUnitsRow, int64, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListHandlingUnitsRow, 0)
	for _, r := range f.hus {
		if arg.WarehouseID != nil && r.WarehouseID != *arg.WarehouseID {
			continue
		}
		if arg.ParentHuID != nil && (r.ParentHuID == nil || *r.ParentHuID != *arg.ParentHuID) {
			continue
		}
		out = append(out, inventorydb.ListHandlingUnitsRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) ListHandlingUnitChildren(_ context.Context, _ []uuid.UUID, id uuid.UUID) ([]inventorydb.ListHandlingUnitChildrenRow, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListHandlingUnitChildrenRow, 0)
	for _, r := range f.hus {
		if r.ParentHuID != nil && *r.ParentHuID == id {
			out = append(out, inventorydb.ListHandlingUnitChildrenRow(r))
		}
	}
	return out, nil
}

func (f *fakeInvStore) UpdateHandlingUnitParentAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, parentID *uuid.UUID, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.UpdateHandlingUnitParentRow, error) {
	f.ensureLogisticsMaps()
	cur, ok := f.hus[id]
	if !ok || cur.RowVersion != rowVersion {
		return inventorydb.UpdateHandlingUnitParentRow{}, pgx.ErrNoRows
	}
	if parentID != nil {
		if _, ok := f.hus[*parentID]; !ok {
			return inventorydb.UpdateHandlingUnitParentRow{}, pgx.ErrNoRows
		}
		seen := map[uuid.UUID]bool{}
		walk := parentID
		for walk != nil && !seen[*walk] {
			if *walk == id {
				return inventorydb.UpdateHandlingUnitParentRow{}, repository.ErrHUCycle
			}
			seen[*walk] = true
			next, ok := f.hus[*walk]
			if !ok {
				break
			}
			walk = next.ParentHuID
		}
	}
	cur.ParentHuID = parentID
	cur.RowVersion++
	f.hus[id] = cur
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.UpdateHandlingUnitParentRow{RowVersion: cur.RowVersion, ParentHuID: parentID}, nil
}

func (f *fakeInvStore) CreateSerialNumberAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateSerialNumberParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateSerialNumberRow, error) {
	f.ensureLogisticsMaps()
	for _, s := range f.serials {
		if s.ItemID == arg.ItemID && s.SerialNo == arg.SerialNo {
			return inventorydb.CreateSerialNumberRow{}, &pgconn.PgError{Code: "23505"}
		}
	}
	id := uuid.New()
	f.serials[id] = inventorydb.GetSerialNumberRow{
		ID: id, OrganizationID: arg.OrganizationID, ItemID: arg.ItemID, SerialNo: arg.SerialNo,
		WarehouseID: arg.WarehouseID, BatchID: arg.BatchID, Status: "InStock",
		SourceDocumentRef: arg.SourceDocumentRef, RowVersion: 1,
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreateSerialNumberRow{ID: id, Status: "InStock", RowVersion: 1}, nil
}

func (f *fakeInvStore) GetSerialNumber(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetSerialNumberRow, error) {
	f.ensureLogisticsMaps()
	r, ok := f.serials[id]
	if !ok {
		return inventorydb.GetSerialNumberRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeInvStore) ListSerialNumbersWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListSerialNumbersParams) ([]inventorydb.ListSerialNumbersRow, int64, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListSerialNumbersRow, 0)
	for _, r := range f.serials {
		if arg.ItemID != nil && r.ItemID != *arg.ItemID {
			continue
		}
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		out = append(out, inventorydb.ListSerialNumbersRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) TransitionSerialNumberAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, status string, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.TransitionSerialNumberRow, error) {
	f.ensureLogisticsMaps()
	cur, ok := f.serials[id]
	if !ok || cur.RowVersion != rowVersion {
		return inventorydb.TransitionSerialNumberRow{}, pgx.ErrNoRows
	}
	cur.Status = status
	cur.RowVersion++
	f.serials[id] = cur
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.TransitionSerialNumberRow{Status: cur.Status, RowVersion: cur.RowVersion}, nil
}

func (f *fakeInvStore) CreatePickWaveWithLinesAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreatePickWaveParams, lines []inventorydb.CreatePickWaveLineParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreatePickWaveRow, error) {
	f.ensureLogisticsMaps()
	id := uuid.New()
	f.waves[id] = inventorydb.GetPickWaveRow{
		ID: id, OrganizationID: arg.OrganizationID, WaveNo: arg.WaveNo, WarehouseID: arg.WarehouseID,
		AssignedTo: arg.AssignedTo, Status: "Planned", RowVersion: 1,
	}
	zero, _ := platform.ParseNumeric("0")
	for _, l := range lines {
		f.waveLines[id] = append(f.waveLines[id], inventorydb.ListPickWaveLinesRow{
			ID: uuid.New(), OrganizationID: l.OrganizationID, PickWaveID: id, LineNo: l.LineNo,
			ItemID: l.ItemID, StorageBinID: l.StorageBinID, BatchID: l.BatchID,
			RequestedQty: l.RequestedQty, PickedQty: zero, Status: "Open", RowVersion: 1,
		})
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreatePickWaveRow{ID: id, Status: "Planned", RowVersion: 1}, nil
}

func (f *fakeInvStore) GetPickWaveDetail(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.PickWaveDetail, error) {
	f.ensureLogisticsMaps()
	h, ok := f.waves[id]
	if !ok {
		return repository.PickWaveDetail{}, pgx.ErrNoRows
	}
	return repository.PickWaveDetail{Header: h, Lines: f.waveLines[id]}, nil
}

func (f *fakeInvStore) ListPickWavesWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListPickWavesParams) ([]inventorydb.ListPickWavesRow, int64, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListPickWavesRow, 0)
	for _, r := range f.waves {
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		out = append(out, inventorydb.ListPickWavesRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) PickWaveLineAndEmit(_ context.Context, _ []uuid.UUID, waveID, lineID uuid.UUID, qty pgtype.Numeric, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (repository.PickWavePickResult, error) {
	f.ensureLogisticsMaps()
	wave, ok := f.waves[waveID]
	if !ok {
		return repository.PickWavePickResult{}, pgx.ErrNoRows
	}
	lines := f.waveLines[waveID]
	idx := -1
	for i, l := range lines {
		if l.ID == lineID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return repository.PickWavePickResult{}, pgx.ErrNoRows
	}
	line := lines[idx]
	picked := platform.NumericToRat(line.PickedQty)
	req := platform.NumericToRat(line.RequestedQty)
	delta := platform.NumericToRat(qty)
	if delta == nil || delta.Sign() <= 0 {
		return repository.PickWavePickResult{}, repository.ErrInvalidQty
	}
	next := new(big.Rat).Add(picked, delta)
	if next.Cmp(req) > 0 {
		return repository.PickWavePickResult{}, repository.ErrPickQtyExceeded
	}
	nextNum, _ := platform.RatToNumeric(next, 4)
	line.PickedQty = nextNum
	line.Status = "Open"
	if next.Cmp(req) == 0 {
		line.Status = "Picked"
	}
	line.RowVersion++
	lines[idx] = line
	f.waveLines[waveID] = lines
	allPicked := true
	for _, l := range lines {
		if l.Status != "Picked" {
			allPicked = false
		}
	}
	nextWave := "Picking"
	if allPicked {
		nextWave = "Picked"
	}
	if wave.Status != nextWave {
		wave.Status = nextWave
		wave.RowVersion++
		f.waves[waveID] = wave
	}
	ev.AggregateID = waveID
	f.outbox = append(f.outbox, ev)
	return repository.PickWavePickResult{
		Line: inventorydb.UpdatePickWaveLinePickedRow{
			PickedQty: line.PickedQty, Status: line.Status, RowVersion: line.RowVersion,
		},
		WaveStatus: wave.Status, WaveRowVersion: wave.RowVersion,
	}, nil
}

func (f *fakeInvStore) CreateSpecialStockBalanceAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateSpecialStockBalanceParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateSpecialStockBalanceRow, error) {
	f.ensureLogisticsMaps()
	id := uuid.New()
	f.specials[id] = inventorydb.GetSpecialStockBalanceRow{
		ID: id, OrganizationID: arg.OrganizationID, SpecialStockType: arg.SpecialStockType,
		VendorID: arg.VendorID, CustomerID: arg.CustomerID, ReferenceNo: arg.ReferenceNo,
		WarehouseID: arg.WarehouseID, ItemID: arg.ItemID, Quantity: arg.Quantity,
		Status: "Active", RowVersion: 1,
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreateSpecialStockBalanceRow{ID: id, Status: "Active", RowVersion: 1}, nil
}

func (f *fakeInvStore) GetSpecialStockBalance(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetSpecialStockBalanceRow, error) {
	f.ensureLogisticsMaps()
	r, ok := f.specials[id]
	if !ok {
		return inventorydb.GetSpecialStockBalanceRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeInvStore) ListSpecialStockBalancesWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListSpecialStockBalancesParams) ([]inventorydb.ListSpecialStockBalancesRow, int64, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListSpecialStockBalancesRow, 0)
	for _, r := range f.specials {
		if arg.SpecialStockType != nil && r.SpecialStockType != *arg.SpecialStockType {
			continue
		}
		if arg.ItemID != nil && r.ItemID != *arg.ItemID {
			continue
		}
		out = append(out, inventorydb.ListSpecialStockBalancesRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) IssueSpecialStockBalanceAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, qty pgtype.Numeric, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.IssueSpecialStockBalanceRow, error) {
	f.ensureLogisticsMaps()
	cur, ok := f.specials[id]
	if !ok || cur.RowVersion != rowVersion {
		return inventorydb.IssueSpecialStockBalanceRow{}, pgx.ErrNoRows
	}
	onHand := platform.NumericToRat(cur.Quantity)
	delta := platform.NumericToRat(qty)
	if delta == nil || delta.Sign() <= 0 {
		return inventorydb.IssueSpecialStockBalanceRow{}, repository.ErrInvalidQty
	}
	if delta.Cmp(onHand) > 0 {
		return inventorydb.IssueSpecialStockBalanceRow{}, repository.ErrSpecialStockInsufficient
	}
	rem := new(big.Rat).Sub(onHand, delta)
	remNum, _ := platform.RatToNumeric(rem, 4)
	st := "Active"
	if rem.Sign() == 0 {
		st = "Closed"
	}
	cur.Quantity = remNum
	cur.Status = st
	cur.RowVersion++
	f.specials[id] = cur
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.IssueSpecialStockBalanceRow{Quantity: remNum, Status: st, RowVersion: cur.RowVersion}, nil
}

func (f *fakeInvStore) CreateQMCertificateAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateQMCertificateParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateQMCertificateRow, error) {
	f.ensureLogisticsMaps()
	for _, c := range f.certs {
		if c.CertificateNo == arg.CertificateNo {
			return inventorydb.CreateQMCertificateRow{}, &pgconn.PgError{Code: "23505"}
		}
	}
	id := uuid.New()
	f.certs[id] = inventorydb.GetQMCertificateRow{
		ID: id, OrganizationID: arg.OrganizationID, CertificateNo: arg.CertificateNo,
		CertificateType: arg.CertificateType, InspectionLotID: arg.InspectionLotID,
		ItemID: arg.ItemID, BatchID: arg.BatchID, VendorID: arg.VendorID,
		IssuedDate: arg.IssuedDate, ValidUntil: arg.ValidUntil, Status: "Draft",
		Notes: arg.Notes, RowVersion: 1,
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreateQMCertificateRow{ID: id, Status: "Draft", RowVersion: 1}, nil
}

func (f *fakeInvStore) GetQMCertificate(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetQMCertificateRow, error) {
	f.ensureLogisticsMaps()
	r, ok := f.certs[id]
	if !ok {
		return inventorydb.GetQMCertificateRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeInvStore) ListQMCertificatesWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListQMCertificatesParams) ([]inventorydb.ListQMCertificatesRow, int64, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListQMCertificatesRow, 0)
	for _, r := range f.certs {
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		if arg.ItemID != nil && r.ItemID != *arg.ItemID {
			continue
		}
		out = append(out, inventorydb.ListQMCertificatesRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) IssueQMCertificateAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.IssueQMCertificateRow, error) {
	f.ensureLogisticsMaps()
	cur, ok := f.certs[id]
	if !ok || cur.RowVersion != rowVersion || cur.Status != "Draft" {
		return inventorydb.IssueQMCertificateRow{}, pgx.ErrNoRows
	}
	now := time.Now().UTC()
	cur.Status = "Issued"
	cur.IssuedDate = pgtype.Date{Time: now, Valid: true}
	cur.RowVersion++
	f.certs[id] = cur
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.IssueQMCertificateRow{Status: cur.Status, RowVersion: cur.RowVersion, IssuedDate: cur.IssuedDate}, nil
}

func (f *fakeInvStore) CreateCAPANotificationAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.CreateCAPANotificationParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateCAPANotificationRow, error) {
	f.ensureLogisticsMaps()
	id := uuid.New()
	f.capas[id] = inventorydb.GetCAPANotificationRow{
		ID: id, OrganizationID: arg.OrganizationID, CapaNo: arg.CapaNo, Source: arg.Source,
		SourceRef: arg.SourceRef, ItemID: arg.ItemID, Severity: arg.Severity, Status: "Open",
		DStep: 1, ProblemDescription: arg.ProblemDescription, OwnerID: arg.OwnerID, DueDate: arg.DueDate, RowVersion: 1,
	}
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.CreateCAPANotificationRow{ID: id, Status: "Open", DStep: 1, RowVersion: 1}, nil
}

func (f *fakeInvStore) GetCAPANotification(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetCAPANotificationRow, error) {
	f.ensureLogisticsMaps()
	r, ok := f.capas[id]
	if !ok {
		return inventorydb.GetCAPANotificationRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeInvStore) ListCAPANotificationsWithCount(_ context.Context, _ []uuid.UUID, arg inventorydb.ListCAPANotificationsParams) ([]inventorydb.ListCAPANotificationsRow, int64, error) {
	f.ensureLogisticsMaps()
	out := make([]inventorydb.ListCAPANotificationsRow, 0)
	for _, r := range f.capas {
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		if arg.Severity != nil && r.Severity != *arg.Severity {
			continue
		}
		out = append(out, inventorydb.ListCAPANotificationsRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakeInvStore) UpdateCAPANotificationAndEmit(_ context.Context, _ []uuid.UUID, arg inventorydb.UpdateCAPANotificationParams, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.UpdateCAPANotificationRow, error) {
	f.ensureLogisticsMaps()
	cur, ok := f.capas[arg.ID]
	if !ok || cur.RowVersion != arg.RowVersion {
		return inventorydb.UpdateCAPANotificationRow{}, pgx.ErrNoRows
	}
	cur.Status = arg.Status
	cur.DStep = arg.DStep
	cur.RootCause = arg.RootCause
	cur.CorrectiveAction = arg.CorrectiveAction
	cur.PreventiveAction = arg.PreventiveAction
	cur.OwnerID = arg.OwnerID
	if arg.DueDate.Valid {
		cur.DueDate = arg.DueDate
	}
	if arg.Status == "Closed" && arg.ClosedAt.Valid {
		cur.ClosedAt = arg.ClosedAt
	}
	cur.RowVersion++
	f.capas[arg.ID] = cur
	ev.AggregateID = arg.ID
	f.outbox = append(f.outbox, ev)
	return inventorydb.UpdateCAPANotificationRow{Status: cur.Status, DStep: cur.DStep, RowVersion: cur.RowVersion}, nil
}

func (f *fakeInvStore) findPlan(id uuid.UUID) int {
	for i := range f.plans {
		if f.plans[i].ID == id {
			return i
		}
	}
	return -1
}

func (f *fakeInvStore) GetInspectionPlanSkipLot(_ context.Context, _ []uuid.UUID, id uuid.UUID) (inventorydb.GetInspectionPlanSkipLotRow, error) {
	idx := f.findPlan(id)
	if idx < 0 {
		return inventorydb.GetInspectionPlanSkipLotRow{}, pgx.ErrNoRows
	}
	p := f.plans[idx]
	return inventorydb.GetInspectionPlanSkipLotRow{
		ID: p.ID, OrganizationID: p.OrganizationID, Code: p.Code, ItemID: p.ItemID,
		InspectionStage: p.InspectionStage, CheckCriteria: p.CheckCriteria, SampleSizePct: p.SampleSizePct,
		IsActive: p.IsActive, SkipLotEnabled: p.SkipLotEnabled, SkipInterval: p.SkipInterval,
		ConsecutivePassed: p.ConsecutivePassed, RowVersion: p.RowVersion,
	}, nil
}

func (f *fakeInvStore) UpdateInspectionPlanSkipLotSettingsAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, enabled bool, interval int32, _ uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.UpdateInspectionPlanSkipLotSettingsRow, error) {
	idx := f.findPlan(id)
	if idx < 0 || f.plans[idx].RowVersion != rowVersion {
		return inventorydb.UpdateInspectionPlanSkipLotSettingsRow{}, pgx.ErrNoRows
	}
	f.plans[idx].SkipLotEnabled = enabled
	f.plans[idx].SkipInterval = interval
	f.plans[idx].RowVersion++
	p := f.plans[idx]
	ev.AggregateID = id
	f.outbox = append(f.outbox, ev)
	return inventorydb.UpdateInspectionPlanSkipLotSettingsRow{
		SkipLotEnabled: p.SkipLotEnabled, SkipInterval: p.SkipInterval,
		ConsecutivePassed: p.ConsecutivePassed, RowVersion: p.RowVersion,
	}, nil
}

func (f *fakeInvStore) RecordInspectionPlanSkipLotResult(_ context.Context, _ []uuid.UUID, id uuid.UUID, passed bool) (int32, error) {
	idx := f.findPlan(id)
	if idx < 0 {
		return 0, pgx.ErrNoRows
	}
	if passed {
		f.plans[idx].ConsecutivePassed++
	} else {
		f.plans[idx].ConsecutivePassed = 0
	}
	return f.plans[idx].ConsecutivePassed, nil
}
