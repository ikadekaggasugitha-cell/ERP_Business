package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listMovements(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var aid *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("assetId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid assetId"))
			return
		}
		aid = &parsed
	}
	rows, total, err := s.store.ListMovements(r.Context(), scope, aid, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]movementDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toMovementDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: items, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createMovement(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	var req struct {
		AssetID             string  `json:"assetId"`
		FromOrganizationRef *string `json:"fromOrganizationRef"`
		ToOrganizationRef   string  `json:"toOrganizationRef"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	aid, err := uuid.Parse(req.AssetID)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("valid assetId is required"))
		return
	}
	toOrg, err := uuid.Parse(req.ToOrganizationRef)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("valid toOrganizationRef is required"))
		return
	}
	var fromOrg *uuid.UUID
	if req.FromOrganizationRef != nil && strings.TrimSpace(*req.FromOrganizationRef) != "" {
		p, e := uuid.Parse(*req.FromOrganizationRef)
		if e != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid fromOrganizationRef"))
			return
		}
		fromOrg = &p
	}
	out, err := s.store.CreateMovement(r.Context(), scope, astdb.CreateAssetMovementParams{
		OrganizationID: scope[0], AssetID: aid,
		FromOrganizationRef: fromOrg, ToOrganizationRef: toOrg, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "status": "Draft", "rowVersion": out.RowVersion})
}

func (s *Server) approveMovement(w http.ResponseWriter, r *http.Request) {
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
	var req struct{}
	idemKey, idemHash, release, handled := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	next, err := s.store.ApproveMovement(r.Context(), scope, id, user, ver)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusOK, next, map[string]any{"id": id, "status": "Approved", "rowVersion": next})
}

func (s *Server) completeMovement(w http.ResponseWriter, r *http.Request) {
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
	var req struct{}
	idemKey, idemHash, release, handled := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	next, err := s.store.CompleteMovementAndEmit(r.Context(), scope, id, scope[0], user, httpx.CorrelationUUID(r), ver)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusOK, next, map[string]any{"id": id, "status": "Completed", "rowVersion": next})
}

func (s *Server) listVerifications(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var aid *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("assetId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid assetId"))
			return
		}
		aid = &parsed
	}
	rows, total, err := s.store.ListVerifications(r.Context(), scope, aid, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]verificationDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toVerificationDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: items, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createVerification(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	var req struct {
		AssetID          string  `json:"assetId"`
		VerificationDate string  `json:"verificationDate"`
		SystemStatus     *string `json:"systemStatus"`
		PhysicalStatus   *string `json:"physicalStatus"`
		DiscrepancyNote  *string `json:"discrepancyNote"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	aid, err := uuid.Parse(req.AssetID)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("valid assetId is required"))
		return
	}
	vd, err := platform.ParseDate(req.VerificationDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("verificationDate must be YYYY-MM-DD"))
		return
	}
	out, err := s.store.RecordVerificationAndEmit(r.Context(), scope, astdb.CreateAssetVerificationParams{
		OrganizationID: scope[0], AssetID: aid, VerificationDate: vd,
		SystemStatus: req.SystemStatus, PhysicalStatus: req.PhysicalStatus, DiscrepancyNote: req.DiscrepancyNote,
		CreatedBy: user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "rowVersion": out.RowVersion})
}
