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
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type createPermReq struct {
	Code   string `json:"code"`
	Module string `json:"module"`
	Action string `json:"action"`
}

type grantPermReq struct {
	PermissionID   uuid.UUID `json:"permissionId"`
	PermissionCode string    `json:"permissionCode,omitempty"`
}

func (s *Server) listPermissions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "security:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var modPtr *string
	if m := strings.TrimSpace(r.URL.Query().Get("module")); m != "" {
		modPtr = &m
	}
	rows, total, err := s.repo.ListPermissionsWithCount(r.Context(), scope, securitydb.ListPermissionsParams{
		Limit:  limit,
		Offset: offset,
		Module: modPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, map[string]any{
			"id":             p.ID,
			"organizationId": p.OrganizationID,
			"code":           p.Code,
			"module":         p.Module,
			"action":         p.Action,
			"rowVersion":     p.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createPermission(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
	if !ok {
		return
	}
	var req createPermReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	mod := strings.TrimSpace(req.Module)
	act := strings.TrimSpace(req.Action)
	if code == "" || mod == "" || act == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code, module, dan action wajib diisi"))
		return
	}
	res, err := s.repo.CreatePermission(r.Context(), scope, securitydb.CreatePermissionParams{
		OrganizationID: scope[0],
		Code:           code,
		Module:         mod,
		Action:         act,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode permission sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, map[string]any{
		"id":         res.ID,
		"code":       code,
		"module":     mod,
		"action":     act,
		"rowVersion": res.RowVersion,
	})
}

func (s *Server) listRolePermissions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "security:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	_, perms, err := s.repo.GetWithPermissions(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := formatPerms(perms)
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(0, len(out), len(out)),
	})
}

func (s *Server) grantRolePermission(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "security:write")
	if !ok {
		return
	}
	roleID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req grantPermReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.PermissionID == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("permissionId wajib diisi"))
		return
	}
	existing, _, err := s.repo.GetWithPermissions(r.Context(), scope, roleID)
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
	if len(httpx.Roles(r.Context())) > 0 && httpx.CallerAdminTier(r.Context()) >= httpx.AdminTierSubsidiary {
		pCode := strings.ToLower(strings.TrimSpace(req.PermissionCode))
		isConsolidation := strings.HasPrefix(pCode, "consolidation.") || strings.HasPrefix(pCode, "consolidation:")
		if !isConsolidation {
			consMod := "consolidation"
			if consPerms, _, lerr := s.repo.ListPermissionsWithCount(r.Context(), scope, securitydb.ListPermissionsParams{
				Limit:  100,
				Offset: 0,
				Module: &consMod,
			}); lerr == nil {
				for _, cp := range consPerms {
					if cp.ID == req.PermissionID {
						isConsolidation = true
						break
					}
				}
			}
		}
		if isConsolidation {
			httpx.WriteError(w, r, httpx.Forbidden("permission konsolidasi hanya boleh diberikan oleh Head Office / Holding Admin"))
			return
		}
	}
	payload, _ := json.Marshal(map[string]any{"roleId": roleID, "permissionId": req.PermissionID})
	_, err = s.repo.GrantPermissionAndEmit(r.Context(), scope, securitydb.CreateRolePermissionParams{
		OrganizationID: existing.OrganizationID,
		RoleID:         roleID,
		PermissionID:   req.PermissionID,
		CreatedBy:      actor,
	}, securitydb.InsertOutboxParams{
		AggregateType:  "Role",
		AggregateID:    roleID,
		EventType:      "security.role.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, 0, map[string]any{
		"roleId":       roleID,
		"permissionId": req.PermissionID,
	})
}

func (s *Server) revokeRolePermission(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "security:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	roleID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	permID, err := httpx.ParseUUIDParam("permissionId", r.PathValue("permissionId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, _, err := s.repo.GetWithPermissions(r.Context(), scope, roleID)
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
	payload, _ := json.Marshal(map[string]any{"roleId": roleID, "permissionId": permID, "revoked": true})
	n, err := s.repo.RevokePermissionAndEmit(r.Context(), scope, securitydb.DeleteRolePermissionParams{
		RoleID:       roleID,
		PermissionID: permID,
	}, securitydb.InsertOutboxParams{
		AggregateType:  "Role",
		AggregateID:    roleID,
		EventType:      "security.role.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.NotFound("permission pada role tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func formatPerms(rows []securitydb.ListRolePermissionsRow) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, map[string]any{
			"id":     p.ID,
			"code":   p.Code,
			"module": p.Module,
			"action": p.Action,
		})
	}
	return out
}
