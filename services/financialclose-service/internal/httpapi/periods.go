package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/fcldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) listPeriodStatuses(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "financialclose:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListPeriodStatuses(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, periodStatusDTO(p))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) upsertPeriodStatus(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	var req struct {
		FinancialOrganizationRef uuid.UUID `json:"financialOrganizationRef"`
		FiscalPeriodRef          uuid.UUID `json:"fiscalPeriodRef"`
		Module                   string    `json:"module"`
		Status                   string    `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.FinancialOrganizationRef == uuid.Nil || req.FiscalPeriodRef == uuid.Nil || strings.TrimSpace(req.Module) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("financialOrganizationRef, fiscalPeriodRef, and module are required"))
		return
	}
	if req.Status != "Open" && req.Status != "PendingClose" && req.Status != "Closed" && req.Status != "Locked" {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_STATUS", "invalid period status"))
		return
	}
	row, err := s.repo.UpsertPeriodStatus(r.Context(), scope, fcldb.UpsertPeriodStatusParams{
		OrganizationID: scope[0], FinancialOrganizationRef: req.FinancialOrganizationRef,
		FiscalPeriodRef: req.FiscalPeriodRef, Module: strings.TrimSpace(req.Module), Status: req.Status, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{"id": row.ID, "status": row.Status, "rowVersion": row.RowVersion})
}

func (s *Server) listReopenings(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "financialclose:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListReopenings(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, rp := range rows {
		out = append(out, reopeningDTO(rp))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) requestReopening(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	var req struct {
		FinancialOrganizationRef uuid.UUID `json:"financialOrganizationRef"`
		FiscalPeriodRef          uuid.UUID `json:"fiscalPeriodRef"`
		Reason                   string    `json:"reason"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.FinancialOrganizationRef == uuid.Nil || req.FiscalPeriodRef == uuid.Nil || strings.TrimSpace(req.Reason) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("financialOrganizationRef, fiscalPeriodRef, and reason are required"))
		return
	}
	created, err := s.repo.RequestReopening(r.Context(), scope, fcldb.CreatePeriodReopeningParams{
		OrganizationID: scope[0], FinancialOrganizationRef: req.FinancialOrganizationRef,
		FiscalPeriodRef: req.FiscalPeriodRef, RequestedBy: user, Reason: strings.TrimSpace(req.Reason), CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{"id": created.ID, "rowVersion": created.RowVersion})
}

func (s *Server) approveReopening(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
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
	next, err := s.repo.ApproveReopeningAndEmit(r.Context(), scope, id, rowVer, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": "Reopened", "rowVersion": next})
}
