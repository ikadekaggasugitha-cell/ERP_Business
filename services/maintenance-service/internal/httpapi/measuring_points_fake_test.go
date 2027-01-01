package httpapi

import (
	"context"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/maintenance-service/internal/mntdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (f *fakeMaintenanceStore) CreateMeasuringPointAndEmit(_ context.Context, _ []uuid.UUID, arg mntdb.CreateMeasuringPointParams, ev mntdb.InsertOutboxParams) (mntdb.CreateMeasuringPointRow, error) {
	if f.points == nil {
		f.points = make(map[uuid.UUID]mntdb.GetMeasuringPointRow)
	}
	id := uuid.New()
	zero, _ := platform.ParseNumeric("0")
	row := mntdb.GetMeasuringPointRow{
		ID: id, OrganizationID: arg.OrganizationID, Code: arg.Code, Name: arg.Name,
		AssetRef: arg.AssetRef, PointType: arg.PointType, Unit: arg.Unit,
		CurrentValue: zero, Status: arg.Status, Description: arg.Description, RowVersion: 1,
	}
	f.points[id] = row
	f.outbox = append(f.outbox, ev)
	return mntdb.CreateMeasuringPointRow{
		ID: row.ID, Code: row.Code, Name: row.Name, AssetRef: row.AssetRef,
		PointType: row.PointType, Unit: row.Unit, CurrentValue: row.CurrentValue,
		Status: row.Status, Description: row.Description, RowVersion: 1,
	}, nil
}

func (f *fakeMaintenanceStore) GetMeasuringPoint(_ context.Context, _ []uuid.UUID, id uuid.UUID) (mntdb.GetMeasuringPointRow, error) {
	row, ok := f.points[id]
	if !ok {
		return mntdb.GetMeasuringPointRow{}, httpx.NotFound("measuring point tidak ditemukan")
	}
	return row, nil
}

func (f *fakeMaintenanceStore) ListMeasuringPointsWithCount(_ context.Context, _ []uuid.UUID, arg mntdb.ListMeasuringPointsParams) ([]mntdb.ListMeasuringPointsRow, int64, error) {
	out := make([]mntdb.ListMeasuringPointsRow, 0)
	for _, p := range f.points {
		if arg.AssetRef != nil && p.AssetRef != *arg.AssetRef {
			continue
		}
		if arg.Status != nil && p.Status != *arg.Status {
			continue
		}
		out = append(out, mntdb.ListMeasuringPointsRow{
			ID: p.ID, OrganizationID: p.OrganizationID, Code: p.Code, Name: p.Name,
			AssetRef: p.AssetRef, PointType: p.PointType, Unit: p.Unit,
			CurrentValue: p.CurrentValue, Status: p.Status, Description: p.Description, RowVersion: p.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakeMaintenanceStore) RecordMeasurementReadingAndEmit(_ context.Context, _ []uuid.UUID, arg mntdb.CreateMeasurementReadingParams, ev mntdb.InsertOutboxParams) (mntdb.CreateMeasurementReadingRow, error) {
	p, ok := f.points[arg.MeasuringPointID]
	if !ok {
		return mntdb.CreateMeasurementReadingRow{}, httpx.NotFound("measuring point tidak ditemukan")
	}
	if p.Status != "Active" {
		return mntdb.CreateMeasurementReadingRow{}, httpx.Unprocessable("MEASURING_POINT_INACTIVE", "measuring point tidak aktif")
	}
	cur := platform.NumericToRat(p.CurrentValue)
	val := platform.NumericToRat(arg.ReadingValue)
	if val.Cmp(cur) < 0 {
		return mntdb.CreateMeasurementReadingRow{}, httpx.Unprocessable("READING_BELOW_CURRENT", "readingValue tidak boleh lebih kecil dari currentValue")
	}
	delta := new(big.Rat).Sub(val, cur)
	deltaNum, _ := platform.RatToNumeric(delta, 4)
	id := uuid.New()
	at := arg.ReadingAt
	if !at.Valid {
		at = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	}
	f.points[arg.MeasuringPointID] = func() mntdb.GetMeasuringPointRow {
		cp := p
		cp.CurrentValue = arg.ReadingValue
		cp.RowVersion++
		return cp
	}()
	f.readings = append(f.readings, mntdb.ListMeasurementReadingsRow{
		ID: id, OrganizationID: p.OrganizationID, MeasuringPointID: p.ID,
		ReadingValue: arg.ReadingValue, DeltaValue: deltaNum, ReadingAt: at,
		RecordedBy: arg.RecordedBy, Notes: arg.Notes, RowVersion: 1,
	})
	f.outbox = append(f.outbox, ev)
	return mntdb.CreateMeasurementReadingRow{
		ID: id, ReadingValue: arg.ReadingValue, DeltaValue: deltaNum, ReadingAt: at, RowVersion: 1,
	}, nil
}

func (f *fakeMaintenanceStore) ListMeasurementReadings(_ context.Context, _ []uuid.UUID, arg mntdb.ListMeasurementReadingsParams) ([]mntdb.ListMeasurementReadingsRow, int64, error) {
	out := make([]mntdb.ListMeasurementReadingsRow, 0)
	for _, r := range f.readings {
		if r.MeasuringPointID == arg.MeasuringPointID {
			out = append(out, r)
		}
	}
	return out, int64(len(out)), nil
}
