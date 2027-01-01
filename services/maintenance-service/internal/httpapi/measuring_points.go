package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/maintenance-service/internal/mntdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type measuringPointDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	AssetRef       uuid.UUID `json:"assetRef"`
	PointType      string    `json:"pointType"`
	Unit           string    `json:"unit"`
	CurrentValue   string    `json:"currentValue"`
	Status         string    `json:"status"`
	Description    *string   `json:"description,omitempty"`
	RowVersion     int32     `json:"rowVersion"`
}

type measurementReadingDTO struct {
	ID               uuid.UUID `json:"id"`
	MeasuringPointID uuid.UUID `json:"measuringPointId"`
	ReadingValue     string    `json:"readingValue"`
	DeltaValue       string    `json:"deltaValue"`
	ReadingAt        string    `json:"readingAt"`
	RecordedBy       uuid.UUID `json:"recordedBy"`
	Notes            *string   `json:"notes,omitempty"`
	RowVersion       int32     `json:"rowVersion"`
}

func defaultUnitForPointType(pt string) string {
	switch pt {
	case "MachineHours":
		return "h"
	case "Kilometers":
		return "km"
	case "Counter":
		return "pcs"
	default:
		return "unit"
	}
}

func (s *Server) listMeasuringPoints(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "maintenance:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var assetRef *uuid.UUID
	if v := strings.TrimSpace(r.URL.Query().Get("assetRef")); v != "" {
		id, err := httpx.ParseUUIDParam("assetRef", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		assetRef = &id
	}
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	rows, total, err := s.store.ListMeasuringPointsWithCount(r.Context(), scope, mntdb.ListMeasuringPointsParams{
		Limit: limit, Offset: offset, AssetRef: assetRef, Status: status,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]measuringPointDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, measuringPointDTO{
			ID: row.ID, OrganizationID: row.OrganizationID, Code: row.Code, Name: row.Name,
			AssetRef: row.AssetRef, PointType: row.PointType, Unit: row.Unit,
			CurrentValue: platform.FormatNumeric(row.CurrentValue, 4), Status: row.Status,
			Description: row.Description, RowVersion: row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createMeasuringPoint(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "maintenance:write")
	if !ok {
		return
	}
	var req struct {
		Code        string  `json:"code"`
		Name        string  `json:"name"`
		AssetRef    string  `json:"assetRef"`
		PointType   string  `json:"pointType"`
		Unit        string  `json:"unit"`
		Status      string  `json:"status"`
		Description *string `json:"description"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" || strings.TrimSpace(req.AssetRef) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code, name, dan assetRef wajib diisi"))
		return
	}
	assetID, err := httpx.ParseUUIDParam("assetRef", req.AssetRef)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	pt := strings.TrimSpace(req.PointType)
	if pt == "" {
		pt = "MachineHours"
	}
	switch pt {
	case "MachineHours", "Kilometers", "Counter", "Gauge":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("pointType tidak valid"))
		return
	}
	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = defaultUnitForPointType(pt)
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "Active"
	}
	if status != "Active" && status != "Inactive" {
		httpx.WriteError(w, r, httpx.BadRequest("status harus Active atau Inactive"))
		return
	}
	out, err := s.store.CreateMeasuringPointAndEmit(r.Context(), scope, mntdb.CreateMeasuringPointParams{
		OrganizationID: scope[0], Code: code, Name: name, AssetRef: assetID,
		PointType: pt, Unit: unit, Status: status, Description: req.Description, CreatedBy: user,
	}, mntdb.InsertOutboxParams{
		AggregateType: "MeasuringPoint", EventType: "maintenance.measuring_point.created",
		Payload: mustMntJSON(map[string]any{
			"code": code, "name": name, "assetRef": assetID.String(), "pointType": pt, "unit": unit,
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode measuring point sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, measuringPointDTO{
		ID: out.ID, OrganizationID: scope[0], Code: out.Code, Name: out.Name, AssetRef: out.AssetRef,
		PointType: out.PointType, Unit: out.Unit,
		CurrentValue: platform.FormatNumeric(out.CurrentValue, 4), Status: out.Status,
		Description: out.Description, RowVersion: out.RowVersion,
	})
}

func (s *Server) getMeasuringPoint(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "maintenance:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.store.GetMeasuringPoint(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "measuring point tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, measuringPointDTO{
		ID: row.ID, OrganizationID: row.OrganizationID, Code: row.Code, Name: row.Name,
		AssetRef: row.AssetRef, PointType: row.PointType, Unit: row.Unit,
		CurrentValue: platform.FormatNumeric(row.CurrentValue, 4), Status: row.Status,
		Description: row.Description, RowVersion: row.RowVersion,
	})
}

func (s *Server) listMeasurementReadings(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "maintenance:read")
	if !ok {
		return
	}
	pointID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.store.ListMeasurementReadings(r.Context(), scope, mntdb.ListMeasurementReadingsParams{
		MeasuringPointID: pointID, Limit: limit, Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]measurementReadingDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, measurementReadingDTO{
			ID: row.ID, MeasuringPointID: row.MeasuringPointID,
			ReadingValue: platform.FormatNumeric(row.ReadingValue, 4),
			DeltaValue:   platform.FormatNumeric(row.DeltaValue, 4),
			ReadingAt:    row.ReadingAt.Time.UTC().Format(time.RFC3339),
			RecordedBy:   row.RecordedBy, Notes: row.Notes, RowVersion: row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createMeasurementReading(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "maintenance:write")
	if !ok {
		return
	}
	pointID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		ReadingValue string  `json:"readingValue"`
		ReadingAt    string  `json:"readingAt,omitempty"`
		Notes        *string `json:"notes,omitempty"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()

	num, err := platform.ParseNumeric(req.ReadingValue)
	if err != nil || platform.NumericToRat(num).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("readingValue harus angka >= 0"))
		return
	}
	at := time.Now().UTC()
	if raw := strings.TrimSpace(req.ReadingAt); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("readingAt harus RFC3339"))
			return
		}
		at = t
	}
	out, err := s.store.RecordMeasurementReadingAndEmit(r.Context(), scope, mntdb.CreateMeasurementReadingParams{
		OrganizationID: scope[0], MeasuringPointID: pointID, ReadingValue: num,
		ReadingAt: pgtype.Timestamptz{Time: at, Valid: true}, RecordedBy: user,
		Notes: req.Notes, CreatedBy: user,
	}, mntdb.InsertOutboxParams{
		AggregateType: "MeasurementReading", EventType: "maintenance.measurement_reading.recorded",
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, measurementReadingDTO{
		ID: out.ID, MeasuringPointID: pointID,
		ReadingValue: platform.FormatNumeric(out.ReadingValue, 4),
		DeltaValue:   platform.FormatNumeric(out.DeltaValue, 4),
		ReadingAt:    out.ReadingAt.Time.UTC().Format(time.RFC3339),
		RecordedBy:   user, Notes: req.Notes, RowVersion: out.RowVersion,
	})
}

func mustMntJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
