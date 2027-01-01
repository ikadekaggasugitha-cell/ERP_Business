package repository

import (
	"context"
	"encoding/json"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/maintenance-service/internal/mntdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *MaintenanceRepository) CreateMeasuringPointAndEmit(ctx context.Context, scope []uuid.UUID, arg mntdb.CreateMeasuringPointParams, ev mntdb.InsertOutboxParams) (mntdb.CreateMeasuringPointRow, error) {
	var out mntdb.CreateMeasuringPointRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.CreateMeasuringPoint(ctx, arg)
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
	return out, httpx.MapDBError(err, "kode measuring point sudah dipakai")
}

func (r *MaintenanceRepository) GetMeasuringPoint(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (mntdb.GetMeasuringPointRow, error) {
	var out mntdb.GetMeasuringPointRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetMeasuringPoint(ctx, id)
		if e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "measuring point tidak ditemukan")
}

func (r *MaintenanceRepository) ListMeasuringPointsWithCount(ctx context.Context, scope []uuid.UUID, arg mntdb.ListMeasuringPointsParams) ([]mntdb.ListMeasuringPointsRow, int64, error) {
	var rows []mntdb.ListMeasuringPointsRow
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountMeasuringPoints(ctx, mntdb.CountMeasuringPointsParams{AssetRef: arg.AssetRef, Status: arg.Status})
		if e != nil {
			return e
		}
		rows, e = q.ListMeasuringPoints(ctx, arg)
		return e
	})
	return rows, total, err
}

// RecordMeasurementReadingAndEmit locks the measuring point, validates that
// the new reading is monotonic (>= current value), stores the delta and emits
// a measurement_reading.recorded outbox event atomically.
func (r *MaintenanceRepository) RecordMeasurementReadingAndEmit(ctx context.Context, scope []uuid.UUID, arg mntdb.CreateMeasurementReadingParams, ev mntdb.InsertOutboxParams) (mntdb.CreateMeasurementReadingRow, error) {
	var out mntdb.CreateMeasurementReadingRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		point, e := q.GetMeasuringPointForUpdate(ctx, arg.MeasuringPointID)
		if e != nil {
			return e
		}
		if point.Status != "Active" {
			return httpx.Unprocessable("MEASURING_POINT_INACTIVE", "measuring point tidak aktif")
		}
		current := platform.NumericToRat(point.CurrentValue)
		reading := platform.NumericToRat(arg.ReadingValue)
		if current == nil || reading == nil {
			return httpx.BadRequest("readingValue tidak valid")
		}
		if reading.Cmp(current) < 0 {
			return httpx.Unprocessable("READING_BELOW_CURRENT", "readingValue tidak boleh lebih kecil dari currentValue")
		}
		delta := new(big.Rat).Sub(reading, current)
		deltaNum, e := platform.RatToNumeric(delta, 4)
		if e != nil {
			return e
		}
		arg.DeltaValue = deltaNum
		arg.OrganizationID = point.OrganizationID
		created, e := q.CreateMeasurementReading(ctx, arg)
		if e != nil {
			return e
		}
		nextVer, e := q.UpdateMeasuringPointValue(ctx, mntdb.UpdateMeasuringPointValueParams{
			ID: point.ID, CurrentValue: arg.ReadingValue,
			UpdatedBy: &arg.RecordedBy, RowVersion: point.RowVersion,
		})
		if e != nil {
			return httpx.Conflict("VERSION_CONFLICT", "measuring point telah berubah")
		}
		_ = nextVer
		payload, _ := json.Marshal(map[string]any{
			"measuringPointId": point.ID.String(), "readingId": created.ID.String(),
			"readingValue": platform.FormatNumeric(created.ReadingValue, 4),
			"deltaValue":   platform.FormatNumeric(created.DeltaValue, 4),
			"readingAt":    created.ReadingAt.Time.UTC().Format("2006-01-02T15:04:05Z07:00"),
		})
		ev.AggregateID = created.ID
		ev.Payload = payload
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = created
		return nil
	})
	return out, httpx.MapDBError(err, "")
}

func (r *MaintenanceRepository) ListMeasurementReadings(ctx context.Context, scope []uuid.UUID, arg mntdb.ListMeasurementReadingsParams) ([]mntdb.ListMeasurementReadingsRow, int64, error) {
	var rows []mntdb.ListMeasurementReadingsRow
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountMeasurementReadings(ctx, arg.MeasuringPointID)
		if e != nil {
			return e
		}
		rows, e = q.ListMeasurementReadings(ctx, arg)
		return e
	})
	return rows, total, err
}
