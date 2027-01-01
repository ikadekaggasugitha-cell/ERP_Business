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

var (
	ErrHUCycle                  = errors.New("parent handling unit membentuk siklus")
	ErrPickQtyExceeded          = errors.New("kuantitas pick melebihi requested qty")
	ErrSpecialStockInsufficient = errors.New("kuantitas special stock tidak mencukupi")
	ErrInvalidQty               = errors.New("kuantitas harus > 0")
)

// PickWaveDetail bundles a pick wave header with its lines.
type PickWaveDetail struct {
	Header inventorydb.GetPickWaveRow
	Lines  []inventorydb.ListPickWaveLinesRow
}

// PickWavePickResult reports the updated line and wave status after a pick.
type PickWavePickResult struct {
	Line           inventorydb.UpdatePickWaveLinePickedRow
	WaveStatus     string
	WaveRowVersion int32
}

// ShouldSkipLot reports whether the next inspection lot may skip inspection.
// Dynamic rule: skip once consecutive accepted lots reach the configured interval.
func ShouldSkipLot(enabled bool, interval, consecutivePassed int32) bool {
	if !enabled || interval <= 0 {
		return false
	}
	return consecutivePassed >= interval
}

func (r *StockRepository) CreateHandlingUnitAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateHandlingUnitParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateHandlingUnitRow, error) {
	var created inventorydb.CreateHandlingUnitRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if arg.ParentHuID != nil {
			if _, e := q.GetHandlingUnit(ctx, *arg.ParentHuID); e != nil {
				return e
			}
		}
		var e error
		if created, e = q.CreateHandlingUnit(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *StockRepository) GetHandlingUnit(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetHandlingUnitRow, error) {
	var out inventorydb.GetHandlingUnitRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetHandlingUnit(ctx, id)
		return e
	})
	return out, err
}

func (r *StockRepository) ListHandlingUnitsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListHandlingUnitsParams) ([]inventorydb.ListHandlingUnitsRow, int64, error) {
	var rows []inventorydb.ListHandlingUnitsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListHandlingUnits(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountHandlingUnits(ctx, inventorydb.CountHandlingUnitsParams{
			WarehouseID: arg.WarehouseID, ParentHuID: arg.ParentHuID,
		})
		return e
	})
	return rows, total, err
}

func (r *StockRepository) ListHandlingUnitChildren(ctx context.Context, scope []uuid.UUID, id uuid.UUID) ([]inventorydb.ListHandlingUnitChildrenRow, error) {
	var rows []inventorydb.ListHandlingUnitChildrenRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListHandlingUnitChildren(ctx, &id)
		return e
	})
	return rows, err
}

func (r *StockRepository) UpdateHandlingUnitParentAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, parentID *uuid.UUID, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.UpdateHandlingUnitParentRow, error) {
	var out inventorydb.UpdateHandlingUnitParentRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetHandlingUnit(ctx, id)
		if e != nil {
			return e
		}
		if cur.RowVersion != rowVersion {
			return pgx.ErrNoRows
		}
		if parentID != nil {
			if _, e = q.GetHandlingUnit(ctx, *parentID); e != nil {
				return e
			}
			ancestors, e := q.ListHandlingUnitAncestorIDs(ctx, *parentID)
			if e != nil {
				return e
			}
			for _, anc := range ancestors {
				if anc == id {
					return ErrHUCycle
				}
			}
		}
		out, e = q.UpdateHandlingUnitParent(ctx, inventorydb.UpdateHandlingUnitParentParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor, ParentHuID: parentID,
		})
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"id": id.String(), "parentHuId": func() *string {
				if parentID == nil {
					return nil
				}
				s := parentID.String()
				return &s
			}(),
		})
		ev.AggregateID = id
		ev.Payload = payload
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *StockRepository) CreateSerialNumberAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateSerialNumberParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateSerialNumberRow, error) {
	var created inventorydb.CreateSerialNumberRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreateSerialNumber(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *StockRepository) GetSerialNumber(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetSerialNumberRow, error) {
	var out inventorydb.GetSerialNumberRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetSerialNumber(ctx, id)
		return e
	})
	return out, err
}

func (r *StockRepository) ListSerialNumbersWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListSerialNumbersParams) ([]inventorydb.ListSerialNumbersRow, int64, error) {
	var rows []inventorydb.ListSerialNumbersRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListSerialNumbers(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountSerialNumbers(ctx, inventorydb.CountSerialNumbersParams{ItemID: arg.ItemID, Status: arg.Status})
		return e
	})
	return rows, total, err
}

func (r *StockRepository) TransitionSerialNumberAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, status string, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.TransitionSerialNumberRow, error) {
	var out inventorydb.TransitionSerialNumberRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.TransitionSerialNumber(ctx, inventorydb.TransitionSerialNumberParams{
			ID: id, RowVersion: rowVersion, Status: status, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{"id": id.String(), "status": status})
		ev.AggregateID = id
		ev.Payload = payload
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *StockRepository) CreatePickWaveWithLinesAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreatePickWaveParams, lines []inventorydb.CreatePickWaveLineParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreatePickWaveRow, error) {
	var created inventorydb.CreatePickWaveRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreatePickWave(ctx, arg); e != nil {
			return e
		}
		for _, l := range lines {
			l.PickWaveID = created.ID
			if e = q.CreatePickWaveLine(ctx, l); e != nil {
				return e
			}
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *StockRepository) GetPickWaveDetail(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (PickWaveDetail, error) {
	var out PickWaveDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetPickWave(ctx, id)
		if e != nil {
			return e
		}
		lines, e := q.ListPickWaveLines(ctx, id)
		if e != nil {
			return e
		}
		out = PickWaveDetail{Header: h, Lines: lines}
		return nil
	})
	return out, err
}

func (r *StockRepository) ListPickWavesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListPickWavesParams) ([]inventorydb.ListPickWavesRow, int64, error) {
	var rows []inventorydb.ListPickWavesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListPickWaves(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountPickWaves(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

func (r *StockRepository) PickWaveLineAndEmit(ctx context.Context, scope []uuid.UUID, waveID, lineID uuid.UUID, qty pgtype.Numeric, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (PickWavePickResult, error) {
	var res PickWavePickResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		wave, e := q.GetPickWave(ctx, waveID)
		if e != nil {
			return e
		}
		line, e := q.GetPickWaveLine(ctx, lineID)
		if e != nil {
			return e
		}
		if line.PickWaveID != waveID {
			return pgx.ErrNoRows
		}
		picked := platform.NumericToRat(line.PickedQty)
		req := platform.NumericToRat(line.RequestedQty)
		delta := platform.NumericToRat(qty)
		if delta == nil || picked == nil || req == nil {
			return ErrInvalidQty
		}
		if delta.Sign() <= 0 {
			return ErrInvalidQty
		}
		next := new(big.Rat).Add(picked, delta)
		if next.Cmp(req) > 0 {
			return ErrPickQtyExceeded
		}
		nextNum, e := platform.RatToNumeric(next, 4)
		if e != nil {
			return e
		}
		lineStatus := "Open"
		if next.Cmp(req) == 0 {
			lineStatus = "Picked"
		}
		updatedLine, e := q.UpdatePickWaveLinePicked(ctx, inventorydb.UpdatePickWaveLinePickedParams{
			ID: line.ID, RowVersion: line.RowVersion, PickedQty: nextNum, Status: lineStatus, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		allLines, e := q.ListPickWaveLines(ctx, waveID)
		if e != nil {
			return e
		}
		allPicked := true
		for _, l := range allLines {
			if l.Status != "Picked" {
				allPicked = false
				break
			}
		}
		waveStatus := wave.Status
		waveVersion := wave.RowVersion
		nextWaveStatus := wave.Status
		if allPicked {
			nextWaveStatus = "Picked"
		} else if wave.Status == "Planned" || wave.Status == "Released" {
			nextWaveStatus = "Picking"
		}
		if nextWaveStatus != wave.Status {
			upd, e := q.UpdatePickWaveStatus(ctx, inventorydb.UpdatePickWaveStatusParams{
				ID: wave.ID, RowVersion: wave.RowVersion, Status: nextWaveStatus, UpdatedBy: &actor,
			})
			if e != nil {
				return e
			}
			waveStatus = upd.Status
			waveVersion = upd.RowVersion
		}
		payload, _ := json.Marshal(map[string]any{
			"pickWaveId": waveID.String(), "lineId": lineID.String(),
			"pickedQty": platform.FormatNumeric(updatedLine.PickedQty, 4), "lineStatus": updatedLine.Status,
			"waveStatus": waveStatus,
		})
		ev.AggregateID = waveID
		ev.Payload = payload
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		res = PickWavePickResult{Line: updatedLine, WaveStatus: waveStatus, WaveRowVersion: waveVersion}
		return nil
	})
	return res, err
}

func (r *StockRepository) CreateSpecialStockBalanceAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateSpecialStockBalanceParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateSpecialStockBalanceRow, error) {
	var created inventorydb.CreateSpecialStockBalanceRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreateSpecialStockBalance(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *StockRepository) GetSpecialStockBalance(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetSpecialStockBalanceRow, error) {
	var out inventorydb.GetSpecialStockBalanceRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetSpecialStockBalance(ctx, id)
		return e
	})
	return out, err
}

func (r *StockRepository) ListSpecialStockBalancesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListSpecialStockBalancesParams) ([]inventorydb.ListSpecialStockBalancesRow, int64, error) {
	var rows []inventorydb.ListSpecialStockBalancesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListSpecialStockBalances(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountSpecialStockBalances(ctx, inventorydb.CountSpecialStockBalancesParams{
			SpecialStockType: arg.SpecialStockType, ItemID: arg.ItemID,
		})
		return e
	})
	return rows, total, err
}

func (r *StockRepository) IssueSpecialStockBalanceAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, qty pgtype.Numeric, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.IssueSpecialStockBalanceRow, error) {
	var out inventorydb.IssueSpecialStockBalanceRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetSpecialStockBalance(ctx, id)
		if e != nil {
			return e
		}
		if cur.RowVersion != rowVersion {
			return pgx.ErrNoRows
		}
		onHand := platform.NumericToRat(cur.Quantity)
		delta := platform.NumericToRat(qty)
		if delta == nil || delta.Sign() <= 0 {
			return ErrInvalidQty
		}
		if onHand == nil {
			onHand = new(big.Rat)
		}
		if delta.Cmp(onHand) > 0 {
			return ErrSpecialStockInsufficient
		}
		remaining := new(big.Rat).Sub(onHand, delta)
		remNum, e := platform.RatToNumeric(remaining, 4)
		if e != nil {
			return e
		}
		status := "Active"
		if remaining.Sign() == 0 {
			status = "Closed"
		}
		out, e = q.IssueSpecialStockBalance(ctx, inventorydb.IssueSpecialStockBalanceParams{
			ID: id, RowVersion: rowVersion, Quantity: remNum, Status: status, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"id": id.String(), "quantity": platform.FormatNumeric(remNum, 4), "status": status,
		})
		ev.AggregateID = id
		ev.Payload = payload
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *StockRepository) CreateQMCertificateAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateQMCertificateParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateQMCertificateRow, error) {
	var created inventorydb.CreateQMCertificateRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreateQMCertificate(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *StockRepository) GetQMCertificate(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetQMCertificateRow, error) {
	var out inventorydb.GetQMCertificateRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetQMCertificate(ctx, id)
		return e
	})
	return out, err
}

func (r *StockRepository) ListQMCertificatesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListQMCertificatesParams) ([]inventorydb.ListQMCertificatesRow, int64, error) {
	var rows []inventorydb.ListQMCertificatesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListQMCertificates(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountQMCertificates(ctx, inventorydb.CountQMCertificatesParams{Status: arg.Status, ItemID: arg.ItemID})
		return e
	})
	return rows, total, err
}

func (r *StockRepository) IssueQMCertificateAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.IssueQMCertificateRow, error) {
	var out inventorydb.IssueQMCertificateRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.IssueQMCertificate(ctx, inventorydb.IssueQMCertificateParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{"id": id.String(), "status": out.Status})
		ev.AggregateID = id
		ev.Payload = payload
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *StockRepository) CreateCAPANotificationAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateCAPANotificationParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateCAPANotificationRow, error) {
	var created inventorydb.CreateCAPANotificationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreateCAPANotification(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *StockRepository) GetCAPANotification(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetCAPANotificationRow, error) {
	var out inventorydb.GetCAPANotificationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetCAPANotification(ctx, id)
		return e
	})
	return out, err
}

func (r *StockRepository) ListCAPANotificationsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListCAPANotificationsParams) ([]inventorydb.ListCAPANotificationsRow, int64, error) {
	var rows []inventorydb.ListCAPANotificationsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListCAPANotifications(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountCAPANotifications(ctx, inventorydb.CountCAPANotificationsParams{Status: arg.Status, Severity: arg.Severity})
		return e
	})
	return rows, total, err
}

func (r *StockRepository) UpdateCAPANotificationAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.UpdateCAPANotificationParams, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.UpdateCAPANotificationRow, error) {
	var out inventorydb.UpdateCAPANotificationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		arg.UpdatedBy = &actor
		var e error
		if out, e = q.UpdateCAPANotification(ctx, arg); e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"id": arg.ID.String(), "status": out.Status, "dStep": out.DStep,
		})
		ev.AggregateID = arg.ID
		ev.Payload = payload
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *StockRepository) GetInspectionPlanSkipLot(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetInspectionPlanSkipLotRow, error) {
	var out inventorydb.GetInspectionPlanSkipLotRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetInspectionPlanSkipLot(ctx, id)
		return e
	})
	return out, err
}

func (r *StockRepository) UpdateInspectionPlanSkipLotSettingsAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, enabled bool, interval int32, actor uuid.UUID, ev inventorydb.InsertOutboxParams) (inventorydb.UpdateInspectionPlanSkipLotSettingsRow, error) {
	var out inventorydb.UpdateInspectionPlanSkipLotSettingsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.UpdateInspectionPlanSkipLotSettings(ctx, inventorydb.UpdateInspectionPlanSkipLotSettingsParams{
			ID: id, RowVersion: rowVersion, SkipLotEnabled: enabled, SkipInterval: interval, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"inspectionPlanId": id.String(), "skipLotEnabled": out.SkipLotEnabled,
			"skipInterval": out.SkipInterval, "consecutivePassed": out.ConsecutivePassed,
		})
		ev.AggregateID = id
		ev.Payload = payload
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *StockRepository) RecordInspectionPlanSkipLotResult(ctx context.Context, scope []uuid.UUID, id uuid.UUID, passed bool) (int32, error) {
	var consecutive int32
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		consecutive, e = r.q.WithTx(tx).RecordInspectionPlanSkipLotResult(ctx, inventorydb.RecordInspectionPlanSkipLotResultParams{
			ID: id, Passed: passed,
		})
		return e
	})
	return consecutive, err
}
