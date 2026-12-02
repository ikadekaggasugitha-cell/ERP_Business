package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/user-service/internal/userdb"
)

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "user:read"); err != nil {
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
	_, roles, err := s.repo.GetWithRoles(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("user tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := formatRoles(roles)
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(0, len(out), len(out)),
	})
}

func (s *Server) assignRole(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "user:write"); err != nil {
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
	userID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req assignRoleReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.RoleID == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("roleId wajib diisi"))
		return
	}
	orgRef := scope[0]
	if rawOrg := strings.TrimSpace(req.OrganizationRefID); rawOrg != "" {
		parsed, perr := httpx.ParseUUIDParam("organizationRefId", rawOrg)
		if perr != nil {
			httpx.WriteError(w, r, perr)
			return
		}
		orgRef = parsed
	}
	if !orgInScope(scope, orgRef) {
		httpx.WriteError(w, r, httpx.Forbidden("organizationRefId berada di luar scope akses"))
		return
	}
	// Tiered Admin Anti-Escalation Guard: an admin can only assign roles strictly below their own tier.
	if len(httpx.Roles(r.Context())) > 0 {
		callerTier := httpx.CallerAdminTier(r.Context())
		if callerTier > httpx.AdminTierSystem && strings.TrimSpace(req.RoleCode) == "" {
			httpx.WriteError(w, r, httpx.Forbidden("roleCode wajib disertakan untuk verifikasi tier admin"))
			return
		}
		targetTier := roleTierForCode(req.RoleCode)
		if !httpx.CanDelegateTier(callerTier, targetTier) {
			httpx.WriteError(w, r, httpx.Forbidden("admin tier tidak cukup untuk menetapkan role ini (privilege escalation ditolak)"))
			return
		}
	}
	payload, _ := json.Marshal(map[string]any{"userId": userID, "roleId": req.RoleID, "organizationRefId": orgRef})
	row, err := s.repo.AssignRoleAndEmit(r.Context(), scope, userdb.CreateUserOrgAssignmentParams{
		OrganizationID:    scope[0],
		UserID:            userID,
		OrganizationRefID: orgRef,
		RoleID:            req.RoleID,
		CreatedBy:         actor,
	}, userdb.InsertOutboxParams{
		AggregateType:  "AppUser",
		AggregateID:    userID,
		EventType:      "user.account.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("user tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "role sudah terpasang"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":                row.ID,
		"userId":            userID,
		"roleId":            req.RoleID,
		"organizationRefId": orgRef,
		"rowVersion":        row.RowVersion,
	})
}

func (s *Server) removeRole(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "user:write"); err != nil {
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
	userID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	roleID, err := httpx.ParseUUIDParam("roleId", r.PathValue("roleId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	orgRef := scope[0]
	if rawOrg := strings.TrimSpace(r.URL.Query().Get("organizationRefId")); rawOrg != "" {
		parsed, perr := httpx.ParseUUIDParam("organizationRefId", rawOrg)
		if perr != nil {
			httpx.WriteError(w, r, perr)
			return
		}
		orgRef = parsed
	}
	if !orgInScope(scope, orgRef) {
		httpx.WriteError(w, r, httpx.Forbidden("organizationRefId berada di luar scope akses"))
		return
	}
	// Tiered Admin Anti-Escalation Guard: an admin can only revoke roles strictly below their own tier.
	if len(httpx.Roles(r.Context())) > 0 {
		callerTier := httpx.CallerAdminTier(r.Context())
		roleCode := strings.TrimSpace(r.URL.Query().Get("roleCode"))
		if callerTier > httpx.AdminTierSystem && roleCode == "" {
			httpx.WriteError(w, r, httpx.Forbidden("roleCode wajib disertakan untuk verifikasi tier admin"))
			return
		}
		targetTier := roleTierForCode(roleCode)
		if !httpx.CanDelegateTier(callerTier, targetTier) {
			httpx.WriteError(w, r, httpx.Forbidden("admin tier tidak cukup untuk mencabut role ini"))
			return
		}
	}
	payload, _ := json.Marshal(map[string]any{"userId": userID, "roleId": roleID, "organizationRefId": orgRef, "removed": true})
	n, err := s.repo.RemoveRoleAndEmit(r.Context(), scope, userdb.RemoveUserOrgAssignmentParams{
		UserID:            userID,
		RoleID:            roleID,
		OrganizationRefID: orgRef,
		UpdatedBy:         &actor,
	}, userdb.InsertOutboxParams{
		AggregateType:  "AppUser",
		AggregateID:    userID,
		EventType:      "user.account.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.NotFound("assignment role tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
