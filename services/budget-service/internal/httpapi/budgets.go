package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listBudgets(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "budget:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		status = &st
	}
	rows, total, err := s.repo.ListBudgets(r.Context(), scope, status, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		out = append(out, budgetDTO(b))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createBudget(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "budget:write")
	if !ok {
		return
	}
	var req struct {
		Code                     string    `json:"code"`
		Name                     string    `json:"name"`
		FinancialOrganizationRef uuid.UUID `json:"financialOrganizationRef"`
		FiscalYearRef            uuid.UUID `json:"fiscalYearRef"`
		Version                  int32     `json:"version"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" || req.FinancialOrganizationRef == uuid.Nil || req.FiscalYearRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("code, name, financialOrganizationRef, and fiscalYearRef are required"))
		return
	}
	ver := req.Version
	if ver <= 0 {
		ver = 1
	}
	created, err := s.repo.CreateBudget(r.Context(), scope, budgetdb.CreateBudgetParams{
		OrganizationID: scope[0], Code: strings.TrimSpace(req.Code), Name: strings.TrimSpace(req.Name),
		FinancialOrganizationRef: req.FinancialOrganizationRef, FiscalYearRef: req.FiscalYearRef,
		Version: ver, Status: "Draft", IsActive: false, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "code": strings.TrimSpace(req.Code), "status": created.Status, "rowVersion": created.RowVersion,
	})
}

func (s *Server) getBudget(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "budget:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	b, lines, err := s.repo.GetBudget(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	lineDTOs := make([]map[string]any, 0, len(lines))
	for _, l := range lines {
		lineDTOs = append(lineDTOs, budgetLineDTO(l))
	}
	httpx.WriteIDResponse(w, http.StatusOK, b.RowVersion, map[string]any{"budget": budgetDTO(b), "lines": lineDTOs})
}

func (s *Server) deleteBudget(w http.ResponseWriter, r *http.Request) {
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
	if err := s.repo.DeleteDraftBudget(r.Context(), scope, budgetdb.DeleteDraftBudgetParams{
		ID: id, RowVersion: rowVer, UpdatedBy: &user,
	}); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func requireBudgetApprove(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, uuid.UUID, bool) {
	scope, user, err := requireScopeAndUser(w, r)
	if err != nil {
		return nil, uuid.Nil, false
	}
	if err := httpx.RequirePermission(r, "budget:approve"); err != nil {
		if httpx.RequirePermission(r, "budget.approve") != nil {
			httpx.WriteError(w, r, err)
			return nil, uuid.Nil, false
		}
	}
	return scope, user, true
}

func requireScopeAndUser(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, uuid.UUID, error) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, err
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, err
	}
	return scope, user, nil
}

func (s *Server) transitionBudget(w http.ResponseWriter, r *http.Request, target string) {
	var (
		scope []uuid.UUID
		user  uuid.UUID
		ok    bool
	)
	if target == "Approved" || target == "Closed" {
		scope, user, ok = requireBudgetApprove(w, r)
	} else {
		scope, user, ok = httpx.RequireWrite(w, r, "budget:write")
	}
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
	next, err := s.repo.TransitionBudgetAndEmit(r.Context(), scope, id, rowVer, target, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": target, "rowVersion": next})
}

func (s *Server) addBudgetLine(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "budget:write")
	if !ok {
		return
	}
	budgetID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		AccountRef    uuid.UUID  `json:"accountRef"`
		CostCenterRef *uuid.UUID `json:"costCenterRef,omitempty"`
		ProjectRef    *uuid.UUID `json:"projectRef,omitempty"`
		PeriodNo      int32      `json:"periodNo"`
		BudgetAmount  string     `json:"budgetAmount"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.AccountRef == uuid.Nil || req.PeriodNo < 1 || req.PeriodNo > 12 {
		httpx.WriteError(w, r, httpx.BadRequest("accountRef and periodNo (1..12) are required"))
		return
	}
	amt, err := platform.ParseNumeric(req.BudgetAmount)
	if err != nil || platform.NumericToRat(amt).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("budgetAmount must be >= 0"))
		return
	}
	created, err := s.repo.AddBudgetLine(r.Context(), scope, budgetdb.CreateBudgetLineParams{
		OrganizationID: scope[0], BudgetID: budgetID, AccountRef: req.AccountRef,
		CostCenterRef: req.CostCenterRef, ProjectRef: req.ProjectRef, PeriodNo: req.PeriodNo, BudgetAmount: amt, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{"id": created.ID, "rowVersion": created.RowVersion})
}

func (s *Server) checkBudget(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "budget:read")
	if !ok {
		return
	}
	var req struct {
		BudgetID        uuid.UUID  `json:"budgetId"`
		AccountRef      *uuid.UUID `json:"accountRef,omitempty"`
		PeriodNo        *int32     `json:"periodNo,omitempty"`
		TransactionType *string    `json:"transactionType,omitempty"`
		RequestedAmount string     `json:"requestedAmount"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.BudgetID == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("budgetId is required"))
		return
	}
	amt, err := platform.ParseNumeric(req.RequestedAmount)
	if err != nil || platform.NumericToRat(amt).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("requestedAmount must be > 0"))
		return
	}
	res, err := s.repo.CheckAvailability(r.Context(), scope, req.BudgetID, req.AccountRef, req.PeriodNo, req.TransactionType, platform.NumericToRat(amt))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !res.Allowed {
		httpx.WriteJSON(w, http.StatusUnprocessableEntity, res)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}
