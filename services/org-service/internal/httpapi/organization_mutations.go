package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/org-service/internal/orgdb"
	"github.com/sinergiinvestasiproperti/erp/services/org-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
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
	var req orgReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name wajib diisi"))
		return
	}
	typeID, err := httpx.ParseUUIDParam("organizationTypeId", req.OrganizationTypeID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	effFrom, err := platform.ParseDate(req.EffectiveFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("effectiveFrom harus YYYY-MM-DD"))
		return
	}
	var effTo pgtype.Date
	if strings.TrimSpace(req.EffectiveTo) != "" {
		effTo, err = platform.ParseDate(req.EffectiveTo)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("effectiveTo harus YYYY-MM-DD"))
			return
		}
		if effTo.Time.Before(effFrom.Time) {
			httpx.WriteError(w, r, httpx.BadRequest("effectiveTo tidak boleh sebelum effectiveFrom"))
			return
		}
	}
	existing, _, err := s.repo.GetWithHierarchy(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("organization tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system organization tidak dapat dimodifikasi"))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version organisasi tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"code": existing.Code, "name": name, "path": existing.Path})
	res, err := s.repo.UpdateAndEmit(r.Context(), scope, orgdb.UpdateOrganizationParams{
		ID:                 id,
		RowVersion:         ver,
		Name:               name,
		OrganizationTypeID: typeID,
		EffectiveFrom:      effFrom,
		EffectiveTo:        effTo,
		UpdatedBy:          &actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "Organization",
		AggregateID:    id,
		EventType:      "org.unit.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "organisasi berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, map[string]any{
		"id":         id,
		"code":       existing.Code,
		"name":       name,
		"status":     res.Status,
		"rowVersion": res.RowVersion,
	})
}

func (s *Server) activate(w http.ResponseWriter, r *http.Request) {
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
	existing, _, err := s.repo.GetWithHierarchy(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("organization tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system organization tidak dapat dimodifikasi"))
		return
	}
	if existing.Status != "Draft" || existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "organisasi bukan Draft atau row_version tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"code": existing.Code, "name": existing.Name, "status": "Active"})
	newVer, err := s.repo.ActivateAndEmit(r.Context(), scope, orgdb.ActivateOrganizationParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, orgdb.InsertOutboxParams{
		AggregateType:  "Organization",
		AggregateID:    id,
		EventType:      "org.unit.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "organisasi berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":         id,
		"code":       existing.Code,
		"name":       existing.Name,
		"status":     "Active",
		"rowVersion": newVer,
	})
}

func (s *Server) deleteOrg(w http.ResponseWriter, r *http.Request) {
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
	existing, _, err := s.repo.GetWithHierarchy(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("organization tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system organization tidak dapat dihapus"))
		return
	}
	n, err := s.repo.DeleteOrganization(r.Context(), scope, orgdb.DeleteOrganizationParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		if errors.Is(err, repository.ErrHasChildren) {
			httpx.WriteError(w, r, httpx.Conflict("HAS_CHILDREN", err.Error()))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version organisasi tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
