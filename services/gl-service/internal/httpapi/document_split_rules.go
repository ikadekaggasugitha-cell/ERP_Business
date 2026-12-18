package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type documentSplitRuleReq struct {
	AccountID         string `json:"accountId"`
	ClearingAccountID string `json:"clearingAccountId"`
	IsActive          *bool  `json:"isActive"`
}

type documentSplitRuleUpdateReq struct {
	ClearingAccountID string `json:"clearingAccountId"`
	IsActive          *bool  `json:"isActive"`
}

type documentSplitRuleDTO struct {
	ID                string `json:"id"`
	OrganizationID    string `json:"organizationId"`
	AccountID         string `json:"accountId"`
	ClearingAccountID string `json:"clearingAccountId"`
	IsActive          bool   `json:"isActive"`
	RowVersion        int32  `json:"rowVersion"`
}

func splitRuleDTO(id, orgID, accountID, clearingID uuid.UUID, active bool, rowVer int32) documentSplitRuleDTO {
	return documentSplitRuleDTO{
		ID:                id.String(),
		OrganizationID:    orgID.String(),
		AccountID:         accountID.String(),
		ClearingAccountID: clearingID.String(),
		IsActive:          active,
		RowVersion:        rowVer,
	}
}

func parseSplitRuleAccount(field, raw string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || parsed == uuid.Nil {
		return uuid.Nil, httpx.BadRequest(field + " harus UUID valid")
	}
	return parsed, nil
}

func (s *Server) createDocumentSplitRule(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.create")
	if !ok {
		return
	}
	var req documentSplitRuleReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	accountID, err := parseSplitRuleAccount("accountId", req.AccountID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	clearingID, err := parseSplitRuleAccount("clearingAccountId", req.ClearingAccountID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if accountID == clearingID {
		httpx.WriteError(w, r, httpx.BadRequest("clearingAccountId harus berbeda dari accountId"))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	created, err := s.repo.CreateDocumentSplitRule(r.Context(), scope, gldb.CreateDocumentSplitRuleParams{
		OrganizationID:    scope[0],
		AccountID:         accountID,
		ClearingAccountID: clearingID,
		IsActive:          active,
		CreatedBy:         user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "rule untuk akun ini sudah ada"))
		return
	}
	dto := splitRuleDTO(created.ID, created.OrganizationID, created.AccountID, created.ClearingAccountID, created.IsActive, created.RowVersion)
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) listDocumentSplitRules(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListDocumentSplitRules(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]documentSplitRuleDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, splitRuleDTO(row.ID, row.OrganizationID, row.AccountID, row.ClearingAccountID, row.IsActive, row.RowVersion))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getDocumentSplitRule(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rule, err := s.repo.GetDocumentSplitRule(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("document split rule tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, rule.RowVersion,
		splitRuleDTO(rule.ID, rule.OrganizationID, rule.AccountID, rule.ClearingAccountID, rule.IsActive, rule.RowVersion))
}

func (s *Server) updateDocumentSplitRule(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.update")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req documentSplitRuleUpdateReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetDocumentSplitRule(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("document split rule tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	clearingID, err := parseSplitRuleAccount("clearingAccountId", req.ClearingAccountID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if clearingID == existing.AccountID {
		httpx.WriteError(w, r, httpx.BadRequest("clearingAccountId harus berbeda dari accountId"))
		return
	}
	active := existing.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}
	n, err := s.repo.UpdateDocumentSplitRule(r.Context(), scope, gldb.UpdateDocumentSplitRuleParams{
		ID:                id,
		ClearingAccountID: clearingID,
		IsActive:          active,
		UpdatedBy:         &user,
		RowVersion:        rowVer,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau rule sudah dihapus"))
		return
	}
	updated, err := s.repo.GetDocumentSplitRule(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion,
		splitRuleDTO(updated.ID, updated.OrganizationID, updated.AccountID, updated.ClearingAccountID, updated.IsActive, updated.RowVersion))
}

func (s *Server) softDeleteDocumentSplitRule(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.update")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if _, err := s.repo.GetDocumentSplitRule(r.Context(), scope, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("document split rule tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	n, err := s.repo.SoftDeleteDocumentSplitRule(r.Context(), scope, gldb.SoftDeleteDocumentSplitRuleParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau rule sudah dihapus"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
