package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/security-service/internal/securitydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type createRoleReq struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	IsSystem         bool   `json:"isSystem"`
	AdminTier        *int   `json:"adminTier,omitempty"`
	DefaultScopeType string `json:"defaultScopeType,omitempty"`
}

type updateRoleReq struct {
	Name      string `json:"name"`
	IsSystem  bool   `json:"isSystem"`
	AdminTier *int   `json:"adminTier,omitempty"`
}

func isReservedAdminRoleCode(code string) bool {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "SYSTEM_ADMIN", "HOLDING_ADMIN", "SUBSIDIARY_ADMIN", "BRANCH_ADMIN":
		return true
	default:
		return false
	}
}

func defaultScopeForRoleCode(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "SYSTEM_ADMIN":
		return "all"
	case "HOLDING_ADMIN":
		return "holding"
	case "SUBSIDIARY_ADMIN":
		return "subsidiary"
	case "BRANCH_ADMIN":
		return "branch"
	default:
		return "organization"
	}
}

func (s *Server) createRole(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
	if !ok {
		return
	}
	var req createRoleReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	if req.IsSystem {
		httpx.WriteError(w, r, httpx.Forbidden("tidak diizinkan membuat system role melalui endpoint tenant"))
		return
	}
	if len(httpx.Roles(r.Context())) > 0 {
		callerTier := httpx.CallerAdminTier(r.Context())
		if isReservedAdminRoleCode(code) && callerTier > httpx.AdminTierSystem {
			httpx.WriteError(w, r, httpx.Forbidden("kode role admin berjenjang hanya boleh dikelola oleh SYSTEM_ADMIN"))
			return
		}
		targetTier := httpx.AdminTierNone
		if req.AdminTier != nil {
			targetTier = *req.AdminTier
		}
		if !httpx.CanDelegateTier(callerTier, targetTier) {
			httpx.WriteError(w, r, httpx.Forbidden("admin tier tidak mencukupi untuk membuat role pada tingkat ini"))
			return
		}
	}
	payload, _ := json.Marshal(map[string]any{"code": code, "name": name, "isSystem": false})
	ev := securitydb.InsertOutboxParams{
		AggregateType:  "Role",
		EventType:      "security.role.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreateAndEmit(r.Context(), scope, securitydb.CreateRoleParams{
		OrganizationID: scope[0],
		Code:           code,
		Name:           name,
		IsSystem:       false,
		CreatedBy:      actor,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode role sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":               created.ID,
		"code":             code,
		"name":             name,
		"isSystem":         false,
		"adminTier":        httpx.AdminTierForRoles([]string{code}),
		"defaultScopeType": defaultScopeForRoleCode(code),
		"rowVersion":       created.RowVersion,
	})
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "security:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var isSys *bool
	if v := strings.TrimSpace(r.URL.Query().Get("isSystem")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("isSystem harus true/false"))
			return
		}
		isSys = &b
	}
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, securitydb.ListRolesParams{
		Limit:    limit,
		Offset:   offset,
		IsSystem: isSys,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, rl := range rows {
		out = append(out, map[string]any{
			"id":               rl.ID,
			"organizationId":   rl.OrganizationID,
			"code":             rl.Code,
			"name":             rl.Name,
			"isSystem":         rl.IsSystem,
			"adminTier":        httpx.AdminTierForRoles([]string{rl.Code}),
			"defaultScopeType": defaultScopeForRoleCode(rl.Code),
			"rowVersion":       rl.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getRole(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "security:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	role, perms, err := s.repo.GetWithPermissions(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, role.RowVersion, map[string]any{
		"id":             role.ID,
		"organizationId": role.OrganizationID,
		"code":           role.Code,
		"name":           role.Name,
		"isSystem":       role.IsSystem,
		"rowVersion":     role.RowVersion,
		"permissions":    formatPerms(perms),
	})
}

func (s *Server) updateRole(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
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
	var req updateRoleReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name wajib diisi"))
		return
	}
	if req.IsSystem {
		httpx.WriteError(w, r, httpx.Forbidden("tidak diizinkan mengubah role menjadi system role"))
		return
	}
	existing, _, err := s.repo.GetWithPermissions(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.IsSystem || existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system role tidak dapat dimodifikasi"))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version role tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"code": existing.Code, "name": name, "isSystem": false})
	newVer, err := s.repo.UpdateAndEmit(r.Context(), scope, securitydb.UpdateRoleParams{
		ID:         id,
		RowVersion: ver,
		Name:       name,
		UpdatedBy:  &actor,
	}, securitydb.InsertOutboxParams{
		AggregateType:  "Role",
		AggregateID:    id,
		EventType:      "security.role.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "role berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":         id,
		"code":       existing.Code,
		"name":       name,
		"isSystem":   false,
		"rowVersion": newVer,
	})
}

func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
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
	existing, _, err := s.repo.GetWithPermissions(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.IsSystem || existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("role sistem tidak boleh dihapus"))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version role tidak cocok"))
		return
	}
	n, err := s.repo.DeleteRole(r.Context(), scope, securitydb.DeleteRoleParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "role berubah secara bersamaan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
