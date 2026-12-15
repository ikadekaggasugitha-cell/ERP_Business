package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/user-service/internal/userdb"
)

type selfDeletionReq struct {
	ConfirmUsername string `json:"confirmUsername"`
	Reason          string `json:"reason"`
}

// requestSelfDeletion implements UU PDP Pasal 17 self-service erasure requests
// for the authenticated user, suspending the account and emitting an outbox audit event.
func (s *Server) requestSelfDeletion(w http.ResponseWriter, r *http.Request) {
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

	var req selfDeletionReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	confirm := strings.TrimSpace(req.ConfirmUsername)
	reason := strings.TrimSpace(req.Reason)
	if confirm == "" || reason == "" {
		httpx.WriteError(w, r, httpx.BadRequest("confirmUsername dan reason wajib diisi"))
		return
	}
	if len(reason) > 500 {
		httpx.WriteError(w, r, httpx.BadRequest("reason maksimal 500 karakter"))
		return
	}

	user, _, err := s.repo.GetWithRoles(r.Context(), scope, actor)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("user tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if user.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("akun sistem tidak dapat mengajukan penghapusan mandiri"))
		return
	}
	if !strings.EqualFold(confirm, user.Username) {
		httpx.WriteError(w, r, httpx.BadRequest("konfirmasi username tidak cocok"))
		return
	}

	payload, _ := json.Marshal(map[string]any{
		"userId":      user.ID,
		"username":    user.Username,
		"email":       user.Email,
		"reason":      reason,
		"legalBasis":  "UU_PDP_PASAL_17",
		"requestedBy": actor,
	})
	res, err := s.repo.ChangeStatusAndEmit(r.Context(), scope, userdb.ChangeUserStatusParams{
		ID:         user.ID,
		RowVersion: user.RowVersion,
		Status:     "Suspended",
		UpdatedBy:  &actor,
	}, userdb.InsertOutboxParams{
		AggregateType:  "AppUser",
		AggregateID:    user.ID,
		EventType:      "user.privacy.deletion_requested",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusAccepted, res.RowVersion, map[string]any{
		"userId":     user.ID,
		"username":   user.Username,
		"status":     res.Status,
		"eventType":  "user.privacy.deletion_requested",
		"rowVersion": res.RowVersion,
	})
}
