package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/security-service/internal/securitydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type createRoleScopeReq struct {
	ScopeType         string `json:"scopeType"`
	OrganizationRefID string `json:"organizationRefId,omitempty"`
}

func validRoleScopeType(v string) bool {
	switch v {
	case "organization", "branch", "self", "all":
		return true
	default:
		return false
	}
}

func (s *Server) listRoleScopes(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "security:read")
	if !ok {
		return
	}
	roleID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListRoleScopes(r.Context(), scope, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":                row.ID,
			"organizationId":    row.OrganizationID,
			"roleId":            row.RoleID,
			"scopeType":         row.ScopeType,
			"organizationRefId": row.OrganizationRefID,
			"rowVersion":        row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) createRoleScope(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
	if !ok {
		return
	}
	roleID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req createRoleScopeReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	scopeType := strings.ToLower(strings.TrimSpace(req.ScopeType))
	if !validRoleScopeType(scopeType) {
		httpx.WriteError(w, r, httpx.BadRequest("scopeType harus salah satu dari organization, branch, self, all"))
		return
	}
	var orgRef *uuid.UUID
	if rawOrg := strings.TrimSpace(req.OrganizationRefID); rawOrg != "" {
		parsed, perr := httpx.ParseUUIDParam("organizationRefId", rawOrg)
		if perr != nil {
			httpx.WriteError(w, r, perr)
			return
		}
		orgRef = &parsed
	}
	payload, _ := json.Marshal(map[string]any{"roleId": roleID, "scopeType": scopeType, "organizationRefId": orgRef})
	res, err := s.repo.CreateRoleScopeAndEmit(r.Context(), scope, securitydb.CreateRoleScopeParams{
		OrganizationID:    scope[0],
		RoleID:            roleID,
		ScopeType:         scopeType,
		OrganizationRefID: orgRef,
		CreatedBy:         actor,
	}, securitydb.InsertOutboxParams{
		AggregateType:  "Role",
		AggregateID:    roleID,
		EventType:      "security.role.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "scope role sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, map[string]any{
		"id":                res.ID,
		"roleId":            roleID,
		"scopeType":         scopeType,
		"organizationRefId": orgRef,
		"rowVersion":        res.RowVersion,
	})
}

func (s *Server) deleteRoleScope(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
	if !ok {
		return
	}
	roleID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scopeID, err := httpx.ParseUUIDParam("scopeId", r.PathValue("scopeId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteRoleScope(r.Context(), scope, securitydb.DeleteRoleScopeParams{
		ID:         scopeID,
		RoleID:     roleID,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "role scope tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
