package httpapi

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/project-service/internal/prjdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listBudgets(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "project:read")
	if !ok {
		return
	}
	pid, err := httpx.ParsePathUUID(r, "projectId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.store.ListBudgets(r.Context(), scope, pid)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]budgetDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toBudgetDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) createBudget(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "project:write")
	if !ok {
		return
	}
	pid, err := httpx.ParsePathUUID(r, "projectId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		WBSElementID string `json:"wbsElementId"`
		Version      int32  `json:"version"`
		BudgetAmount string `json:"budgetAmount"`
		IsBaseline   bool   `json:"isBaseline"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	wbsID, err := uuid.Parse(req.WBSElementID)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("valid wbsElementId is required"))
		return
	}
	amt, err := parsePositiveNumeric(req.BudgetAmount, "budgetAmount")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver := req.Version
	if ver <= 0 {
		ver = 1
	}
	out, err := s.store.CreateBudget(r.Context(), scope, prjdb.CreateProjectBudgetParams{
		OrganizationID: scope[0], ProjectID: pid, WbsElementID: wbsID,
		Version: ver, BudgetAmount: amt, IsBaseline: req.IsBaseline, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "status": "Draft", "rowVersion": out.RowVersion})
}

func (s *Server) approveBudget(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "project:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct{}
	idemKey, idemHash, release, handled := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	next, err := s.store.ApproveBudget(r.Context(), scope, id, user, ver)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusOK, next, map[string]any{"id": id, "status": "Approved", "rowVersion": next})
}

func (s *Server) listCosts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "project:read")
	if !ok {
		return
	}
	pid, err := httpx.ParsePathUUID(r, "projectId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.store.ListCosts(r.Context(), scope, pid)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]costDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toCostDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) createCost(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "project:write")
	if !ok {
		return
	}
	pid, err := httpx.ParsePathUUID(r, "projectId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		WBSElementID      string  `json:"wbsElementId"`
		CostType          string  `json:"costType"`
		Amount            string  `json:"amount"`
		SourceDocumentRef *string `json:"sourceDocumentRef"`
		PostingDate       string  `json:"postingDate"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	wbsID, err := uuid.Parse(req.WBSElementID)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("valid wbsElementId is required"))
		return
	}
	switch req.CostType {
	case "Labor", "Material", "Subcontractor", "Overhead":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("costType must be Labor, Material, Subcontractor, or Overhead"))
		return
	}
	amt, err := parsePositiveNumeric(req.Amount, "amount")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	pDate, err := platform.ParseDate(req.PostingDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("postingDate must be YYYY-MM-DD"))
		return
	}
	out, err := s.store.CreateCost(r.Context(), scope, prjdb.CreateProjectCostParams{
		OrganizationID: scope[0], ProjectID: pid, WbsElementID: wbsID,
		CostType: req.CostType, Amount: amt, SourceDocumentRef: req.SourceDocumentRef,
		PostingDate: pDate, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "rowVersion": out.RowVersion})
}

func (s *Server) listProgress(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "project:read")
	if !ok {
		return
	}
	wbsID, err := httpx.ParsePathUUID(r, "wbsId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.store.ListProgress(r.Context(), scope, wbsID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items := make([]progressDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toProgressDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) upsertProgress(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "project:write")
	if !ok {
		return
	}
	wbsID, err := httpx.ParsePathUUID(r, "wbsId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		PeriodDate          string `json:"periodDate"`
		PhysicalProgressPct string `json:"physicalProgressPct"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()
	pDate, err := platform.ParseDate(req.PeriodDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("periodDate must be YYYY-MM-DD"))
		return
	}
	pct, err := platform.ParseNumeric(strings.TrimSpace(req.PhysicalProgressPct))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid physicalProgressPct"))
		return
	}
	rat := platform.NumericToRat(pct)
	if rat == nil || rat.Sign() < 0 || rat.Cmp(big.NewRat(100, 1)) > 0 {
		httpx.WriteError(w, r, httpx.BadRequest("physicalProgressPct must be between 0 and 100"))
		return
	}
	out, err := s.store.UpsertProgress(r.Context(), scope, prjdb.UpsertProjectProgressParams{
		OrganizationID: scope[0], WbsElementID: wbsID, PeriodDate: pDate,
		PhysicalProgressPct: pct, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, map[string]any{"id": out.ID, "rowVersion": out.RowVersion})
}
