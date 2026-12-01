package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listPolicies(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "budget:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListPolicies(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, policyDTO(p))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "budget:write")
	if !ok {
		return
	}
	var req struct {
		AccountRef      *uuid.UUID `json:"accountRef,omitempty"`
		TransactionType *string    `json:"transactionType,omitempty"`
		ControlType     string     `json:"controlType"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.ControlType != "HardStop" && req.ControlType != "SoftWarning" && req.ControlType != "ApprovalOverride" {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_CONTROL_TYPE", "controlType must be HardStop, SoftWarning, or ApprovalOverride"))
		return
	}
	created, err := s.repo.CreatePolicy(r.Context(), scope, budgetdb.CreateBudgetPolicyParams{
		OrganizationID: scope[0], AccountRef: req.AccountRef, TransactionType: req.TransactionType,
		ControlType: req.ControlType, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{"id": created.ID, "rowVersion": created.RowVersion})
}

func (s *Server) listCommitments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "budget:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var bid *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("budgetId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid budgetId"))
			return
		}
		bid = &parsed
	}
	rows, total, err := s.repo.ListCommitments(r.Context(), scope, bid, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, c := range rows {
		out = append(out, commitmentDTO(c))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createCommitment(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "budget:write")
	if !ok {
		return
	}
	var req struct {
		BudgetID          uuid.UUID `json:"budgetId"`
		SourceDocumentRef string    `json:"sourceDocumentRef"`
		CommittedAmount   string    `json:"committedAmount"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.BudgetID == uuid.Nil || strings.TrimSpace(req.SourceDocumentRef) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("budgetId and sourceDocumentRef are required"))
		return
	}
	amt, err := platform.ParseNumeric(req.CommittedAmount)
	if err != nil || platform.NumericToRat(amt).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("committedAmount must be > 0"))
		return
	}
	created, err := s.repo.CreateCommitmentAndEmit(r.Context(), scope, budgetdb.CreateBudgetCommitmentParams{
		OrganizationID: scope[0], BudgetID: req.BudgetID, SourceDocumentRef: strings.TrimSpace(req.SourceDocumentRef),
		CommittedAmount: amt, CreatedBy: user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "status": created.Status, "rowVersion": created.RowVersion,
	})
}

func (s *Server) transitionCommitment(w http.ResponseWriter, r *http.Request, status string) {
	scope, user, ok := httpx.RequireWrite(w, r, "budget:write")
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
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, nil)
	if done {
		return
	}
	defer release()
	next, err := s.repo.TransitionCommitment(r.Context(), scope, id, rowVer, status, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": status, "rowVersion": next})
}
