package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/org-service/internal/orgdb"
	"github.com/sinergiinvestasiproperti/erp/services/org-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type functionalUnitReq struct {
	UnitType          string `json:"unitType"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	OrganizationRefID string `json:"organizationRefId"`
	IsActive          *bool  `json:"isActive"`
}

type functionalUnitUpdateReq struct {
	Name              string `json:"name"`
	OrganizationRefID string `json:"organizationRefId"`
	IsActive          *bool  `json:"isActive"`
}

type functionalAssignmentReq struct {
	AssignmentType string `json:"assignmentType"`
	SourceUnitID   string `json:"sourceUnitId"`
	TargetUnitID   string `json:"targetUnitId"`
}

func functionalUnitPayload(unitType, code, name string, orgRefID *uuid.UUID, active bool) map[string]any {
	var ref any
	if orgRefID != nil {
		ref = orgRefID.String()
	}
	return map[string]any{
		"unitType":          unitType,
		"code":              code,
		"name":              name,
		"organizationRefId": ref,
		"isActive":          active,
	}
}

func optionalUUID(field, raw string) (*uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return nil, httpx.BadRequest(field + " harus UUID valid")
	}
	return &parsed, nil
}

func (s *Server) createFunctionalUnit(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req functionalUnitReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	unitType := strings.ToUpper(strings.TrimSpace(req.UnitType))
	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	if !repository.ValidFunctionalUnitType(unitType) {
		httpx.WriteError(w, r, httpx.BadRequest("unitType tidak valid"))
		return
	}
	if code == "" || name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	orgRefID, err := optionalUUID("organizationRefId", req.OrganizationRefID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	payload, _ := json.Marshal(functionalUnitPayload(unitType, code, name, orgRefID, active))
	created, err := s.repo.CreateFunctionalUnitAndEmit(r.Context(), scope, orgdb.CreateFunctionalUnitParams{
		OrganizationID:    scope[0],
		UnitType:          unitType,
		Code:              code,
		Name:              name,
		OrganizationRefID: orgRefID,
		IsActive:          active,
		CreatedBy:         actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "FunctionalUnit",
		EventType:      "org.functional_unit.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode unit sudah dipakai pada unitType ini"))
		return
	}
	resp := functionalUnitPayload(unitType, code, name, orgRefID, active)
	resp["id"] = created.ID
	resp["organizationId"] = scope[0]
	resp["rowVersion"] = created.RowVersion
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, resp)
}

func (s *Server) listFunctionalUnits(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:read"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var unitTypePtr *string
	if raw := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("unitType"))); raw != "" {
		if !repository.ValidFunctionalUnitType(raw) {
			httpx.WriteError(w, r, httpx.BadRequest("unitType tidak valid"))
			return
		}
		unitTypePtr = &raw
	}
	orgRefID, err := optionalUUID("organizationRefId", r.URL.Query().Get("organizationRefId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, total, err := s.repo.ListFunctionalUnitsWithCount(r.Context(), scope, orgdb.ListFunctionalUnitsParams{
		Limit:             limit,
		Offset:            offset,
		UnitType:          unitTypePtr,
		OrganizationRefID: orgRefID,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, u := range rows {
		item := functionalUnitPayload(u.UnitType, u.Code, u.Name, u.OrganizationRefID, u.IsActive)
		item["id"] = u.ID
		item["organizationId"] = u.OrganizationID
		item["rowVersion"] = u.RowVersion
		out = append(out, item)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getFunctionalUnit(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:read"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	u, err := s.repo.GetFunctionalUnit(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("functional unit tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	resp := functionalUnitPayload(u.UnitType, u.Code, u.Name, u.OrganizationRefID, u.IsActive)
	resp["id"] = u.ID
	resp["organizationId"] = u.OrganizationID
	resp["rowVersion"] = u.RowVersion
	httpx.WriteIDResponse(w, http.StatusOK, u.RowVersion, resp)
}

func (s *Server) updateFunctionalUnit(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	var req functionalUnitUpdateReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name wajib diisi"))
		return
	}
	orgRefID, err := optionalUUID("organizationRefId", req.OrganizationRefID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetFunctionalUnit(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("functional unit tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version functional unit tidak cocok"))
		return
	}
	active := existing.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}
	payload, _ := json.Marshal(functionalUnitPayload(existing.UnitType, existing.Code, name, orgRefID, active))
	updated, err := s.repo.UpdateFunctionalUnitAndEmit(r.Context(), scope, orgdb.UpdateFunctionalUnitParams{
		ID:                id,
		RowVersion:        ver,
		Name:              name,
		OrganizationRefID: orgRefID,
		IsActive:          active,
		UpdatedBy:         &actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "FunctionalUnit",
		EventType:      "org.functional_unit.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "functional unit berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	resp := functionalUnitPayload(updated.UnitType, updated.Code, updated.Name, updated.OrganizationRefID, updated.IsActive)
	resp["id"] = updated.ID
	resp["organizationId"] = updated.OrganizationID
	resp["rowVersion"] = updated.RowVersion
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion, resp)
}

func (s *Server) deleteFunctionalUnit(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	existing, err := s.repo.GetFunctionalUnit(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("functional unit tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version functional unit tidak cocok"))
		return
	}
	payloadMap := functionalUnitPayload(existing.UnitType, existing.Code, existing.Name, existing.OrganizationRefID, existing.IsActive)
	payloadMap["id"] = existing.ID
	payloadMap["deleted"] = true
	payload, _ := json.Marshal(payloadMap)
	n, err := s.repo.DeleteFunctionalUnitAndEmit(r.Context(), scope, orgdb.DeleteFunctionalUnitParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "FunctionalUnit",
		EventType:      "org.functional_unit.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, repository.ErrFunctionalUnitInUse) {
			httpx.WriteError(w, r, httpx.Conflict("HAS_ASSIGNMENTS", err.Error()))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version functional unit tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createFunctionalAssignment(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req functionalAssignmentReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	assignmentType := strings.ToUpper(strings.TrimSpace(req.AssignmentType))
	if !repository.ValidFunctionalAssignmentType(assignmentType) {
		httpx.WriteError(w, r, httpx.BadRequest("assignmentType tidak valid"))
		return
	}
	sourceID, err := httpx.ParseUUIDParam("sourceUnitId", req.SourceUnitID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	targetID, err := httpx.ParseUUIDParam("targetUnitId", req.TargetUnitID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if sourceID == targetID {
		httpx.WriteError(w, r, httpx.BadRequest("sourceUnitId dan targetUnitId tidak boleh sama"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"assignmentType": assignmentType,
		"sourceUnitId":   sourceID.String(),
		"targetUnitId":   targetID.String(),
	})
	created, err := s.repo.CreateFunctionalAssignmentAndEmit(r.Context(), scope, orgdb.CreateFunctionalAssignmentParams{
		OrganizationID: scope[0],
		AssignmentType: assignmentType,
		SourceUnitID:   sourceID,
		TargetUnitID:   targetID,
		CreatedBy:      actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "FunctionalAssignment",
		EventType:      "org.functional_assignment.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrFunctionalUnitNotFound):
			httpx.WriteError(w, r, httpx.BadRequest("sourceUnitId atau targetUnitId tidak ditemukan"))
		case errors.Is(err, repository.ErrFunctionalAssignmentPairInvalid):
			httpx.WriteError(w, r, httpx.BadRequest("assignmentType tidak sesuai dengan tipe unit source/target"))
		default:
			httpx.WriteError(w, r, httpx.MapDBError(err, "assignment sudah terdaftar"))
		}
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":             created.ID,
		"organizationId": scope[0],
		"assignmentType": assignmentType,
		"sourceUnitId":   sourceID,
		"targetUnitId":   targetID,
		"rowVersion":     created.RowVersion,
	})
}

func (s *Server) listFunctionalAssignments(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:read"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var assignmentTypePtr *string
	if raw := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("assignmentType"))); raw != "" {
		if !repository.ValidFunctionalAssignmentType(raw) {
			httpx.WriteError(w, r, httpx.BadRequest("assignmentType tidak valid"))
			return
		}
		assignmentTypePtr = &raw
	}
	sourceID, err := optionalUUID("sourceUnitId", r.URL.Query().Get("sourceUnitId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	targetID, err := optionalUUID("targetUnitId", r.URL.Query().Get("targetUnitId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, total, err := s.repo.ListFunctionalAssignmentsWithCount(r.Context(), scope, orgdb.ListFunctionalAssignmentsParams{
		Limit:          limit,
		Offset:         offset,
		AssignmentType: assignmentTypePtr,
		SourceUnitID:   sourceID,
		TargetUnitID:   targetID,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, a := range rows {
		out = append(out, map[string]any{
			"id":             a.ID,
			"organizationId": a.OrganizationID,
			"assignmentType": a.AssignmentType,
			"sourceUnitId":   a.SourceUnitID,
			"sourceCode":     a.SourceCode,
			"sourceName":     a.SourceName,
			"sourceUnitType": a.SourceUnitType,
			"targetUnitId":   a.TargetUnitID,
			"targetCode":     a.TargetCode,
			"targetName":     a.TargetName,
			"targetUnitType": a.TargetUnitType,
			"rowVersion":     a.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) deleteFunctionalAssignment(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "org:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	existing, err := s.repo.GetFunctionalAssignment(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("functional assignment tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version functional assignment tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"assignmentType": existing.AssignmentType,
		"sourceUnitId":   existing.SourceUnitID.String(),
		"targetUnitId":   existing.TargetUnitID.String(),
		"deleted":        true,
	})
	n, err := s.repo.DeleteFunctionalAssignmentAndEmit(r.Context(), scope, orgdb.DeleteFunctionalAssignmentParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "FunctionalAssignment",
		EventType:      "org.functional_assignment.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version functional assignment tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
