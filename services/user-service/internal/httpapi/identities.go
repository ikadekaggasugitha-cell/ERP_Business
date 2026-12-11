package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/user-service/internal/userdb"
)

type linkIdentityReq struct {
	Provider string `json:"provider"`
	Subject  string `json:"subject"`
}

func (s *Server) listIdentities(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "user:read")
	if !ok {
		return
	}
	userID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListIdentities(r.Context(), scope, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("user tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID,
			"organizationId": row.OrganizationID,
			"userId":         row.UserID,
			"provider":       row.Provider,
			"subject":        row.Subject,
			"rowVersion":     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) linkIdentity(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "user:write")
	if !ok {
		return
	}
	userID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req linkIdentityReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	subject := strings.TrimSpace(req.Subject)
	if provider == "" || subject == "" {
		httpx.WriteError(w, r, httpx.BadRequest("provider dan subject wajib diisi"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"userId": userID, "provider": provider, "subject": subject})
	res, err := s.repo.LinkIdentityAndEmit(r.Context(), scope, userdb.CreateUserIdentityParams{
		OrganizationID: scope[0],
		UserID:         userID,
		Provider:       provider,
		Subject:        subject,
		CreatedBy:      actor,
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
		httpx.WriteError(w, r, httpx.MapDBError(err, "identitas federasi sudah tertaut"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, map[string]any{
		"id":         res.ID,
		"userId":     userID,
		"provider":   provider,
		"subject":    subject,
		"rowVersion": res.RowVersion,
	})
}

func (s *Server) unlinkIdentity(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "user:write")
	if !ok {
		return
	}
	userID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	identityID, err := httpx.ParseUUIDParam("identityId", r.PathValue("identityId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.UnlinkIdentity(r.Context(), scope, userdb.DeleteUserIdentityParams{
		ID:         identityID,
		UserID:     userID,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "identitas tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getByIdentity(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "user:read")
	if !ok {
		return
	}
	provider := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("provider")))
	subject := strings.TrimSpace(r.URL.Query().Get("subject"))
	if provider == "" || subject == "" {
		httpx.WriteError(w, r, httpx.BadRequest("query provider dan subject wajib diisi"))
		return
	}
	u, roles, err := s.repo.GetByIdentityWithRoles(r.Context(), scope, provider, subject)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("user tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id":                    u.ID,
		"organizationId":        u.OrganizationID,
		"username":              u.Username,
		"email":                 u.Email,
		"fullName":              u.FullName,
		"status":                u.Status,
		"defaultOrganizationId": u.DefaultOrganizationID,
		"rowVersion":            u.RowVersion,
		"roles":                 formatRoles(roles),
	})
}
