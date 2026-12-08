package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func validAssetStatus(st string) bool {
	switch st {
	case "Active", "UnderMaintenance", "Idle", "Damaged", "Disposed":
		return true
	}
	return false
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" {
		st = &v
	}
	rows, total, err := s.store.ListAssets(r.Context(), scope, st, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]assetDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toAssetDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: items, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	var req struct {
		AssetCode       string          `json:"assetCode"`
		Name            string          `json:"name"`
		Category        string          `json:"category"`
		Specification   json.RawMessage `json:"specification"`
		AcquisitionDate *string         `json:"acquisitionDate"`
		OrganizationRef *string         `json:"organizationRef"`
		FixedAssetRef        *string         `json:"fixedAssetRef"`
		Barcode              *string         `json:"barcode"`
		FunctionalLocationID *string         `json:"functionalLocationId"`
		Status               string          `json:"status"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	if strings.TrimSpace(req.AssetCode) == "" || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Category) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("assetCode, name, and category are required"))
		return
	}
	st := strings.TrimSpace(req.Status)
	if st == "" {
		st = "Active"
	}
	if !validAssetStatus(st) {
		httpx.WriteError(w, r, httpx.BadRequest("invalid asset status"))
		return
	}
	acqDate, err := platform.ParseOptionalDate(req.AcquisitionDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("acquisitionDate must be YYYY-MM-DD"))
		return
	}
	orgRef := scope[0]
	if req.OrganizationRef != nil && strings.TrimSpace(*req.OrganizationRef) != "" {
		p, err := uuid.Parse(*req.OrganizationRef)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid organizationRef"))
			return
		}
		orgRef = p
	}
	var faRef *uuid.UUID
	if req.FixedAssetRef != nil && strings.TrimSpace(*req.FixedAssetRef) != "" {
		p, err := uuid.Parse(*req.FixedAssetRef)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid fixedAssetRef"))
			return
		}
		faRef = &p
	}
	var flID *uuid.UUID
	if req.FunctionalLocationID != nil && strings.TrimSpace(*req.FunctionalLocationID) != "" {
		p, err := uuid.Parse(strings.TrimSpace(*req.FunctionalLocationID))
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid functionalLocationId"))
			return
		}
		flID = &p
	}
	out, err := s.store.CreateAsset(r.Context(), scope, astdb.CreateAssetParams{
		OrganizationID: scope[0], AssetCode: strings.TrimSpace(req.AssetCode), Name: strings.TrimSpace(req.Name),
		Category: strings.TrimSpace(req.Category), Specification: req.Specification, AcquisitionDate: acqDate,
		OrganizationRef: orgRef, FixedAssetRef: faRef, Barcode: req.Barcode, FunctionalLocationID: flID, Status: st, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "status": st, "rowVersion": out.RowVersion})
}

func (s *Server) getAsset(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.store.GetAsset(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, toAssetDTO(row))
}

func (s *Server) updateAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Name                 string          `json:"name"`
		Category             string          `json:"category"`
		Specification        json.RawMessage `json:"specification"`
		Barcode              *string         `json:"barcode"`
		FunctionalLocationID *string         `json:"functionalLocationId"`
		Status               string          `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Category) == "" || !validAssetStatus(req.Status) {
		httpx.WriteError(w, r, httpx.BadRequest("name, category, and valid status are required"))
		return
	}
	var flID *uuid.UUID
	if req.FunctionalLocationID != nil && strings.TrimSpace(*req.FunctionalLocationID) != "" {
		p, err := uuid.Parse(strings.TrimSpace(*req.FunctionalLocationID))
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid functionalLocationId"))
			return
		}
		flID = &p
	}
	next, err := s.store.UpdateAsset(r.Context(), scope, astdb.UpdateAssetParams{
		ID: id, Name: strings.TrimSpace(req.Name), Category: strings.TrimSpace(req.Category),
		Specification: req.Specification, Barcode: req.Barcode, FunctionalLocationID: flID, Status: req.Status, UpdatedBy: &user, RowVersion: ver,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, next, map[string]any{"id": id, "rowVersion": next})
}

func (s *Server) deleteAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.store.DeleteAsset(r.Context(), scope, id, user, ver); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listLocations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	aid, err := httpx.ParseUUIDParam("assetId", r.PathValue("assetId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.store.ListLocationHistory(r.Context(), scope, aid)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]locationHistoryDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toLocationHistoryDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) createLocation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	aid, err := httpx.ParseUUIDParam("assetId", r.PathValue("assetId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		OrganizationRef *string `json:"organizationRef"`
		WarehouseRef    *string `json:"warehouseRef"`
		LocationNote    *string `json:"locationNote"`
		EffectiveFrom   string  `json:"effectiveFrom"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	eff, err := platform.ParseDate(req.EffectiveFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("effectiveFrom must be YYYY-MM-DD"))
		return
	}
	orgRef := scope[0]
	if req.OrganizationRef != nil && strings.TrimSpace(*req.OrganizationRef) != "" {
		p, e := uuid.Parse(*req.OrganizationRef)
		if e != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid organizationRef"))
			return
		}
		orgRef = p
	}
	var whRef *uuid.UUID
	if req.WarehouseRef != nil && strings.TrimSpace(*req.WarehouseRef) != "" {
		p, e := uuid.Parse(*req.WarehouseRef)
		if e != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid warehouseRef"))
			return
		}
		whRef = &p
	}
	out, err := s.store.CreateLocationHistory(r.Context(), scope, astdb.CreateLocationHistoryParams{
		OrganizationID: scope[0], AssetID: aid, OrganizationRef: orgRef, WarehouseRef: whRef,
		LocationNote: req.LocationNote, EffectiveFrom: eff, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "rowVersion": out.RowVersion})
}
