package httpapi

import (
	"net/http"
	"strings"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) createFinOrg(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	var req finOrgReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	orgRef, err := httpx.ParseUUIDParam("organizationRefId", req.OrganizationRefID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	coaID, err := httpx.ParseUUIDParam("chartOfAccountsId", req.ChartOfAccountsID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	calID, err := httpx.ParseUUIDParam("fiscalCalendarId", req.FiscalCalendarID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ccy := strings.ToUpper(httpx.DefaultString(req.FunctionalCurrencyCode, "IDR"))
	if len(ccy) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("functionalCurrencyCode harus 3 huruf ISO"))
		return
	}
	created, err := s.repo.CreateFinancialOrg(r.Context(), scope, coadb.CreateFinancialOrganizationParams{
		OrganizationID:         scope[0],
		Code:                   strings.TrimSpace(req.Code),
		Name:                   strings.TrimSpace(req.Name),
		OrganizationRefID:      orgRef,
		FunctionalCurrencyCode: ccy,
		ChartOfAccountsID:      coaID,
		FiscalCalendarID:       calID,
		CreatedBy:              user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode financial organization sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{"id": created.ID.String(), "rowVersion": created.RowVersion})
}

func (s *Server) listFinOrgs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListFinancialOrgsWithCount(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":                     row.ID.String(),
			"code":                   row.Code,
			"name":                   row.Name,
			"organizationRefId":      row.OrganizationRefID.String(),
			"functionalCurrencyCode": row.FunctionalCurrencyCode,
			"chartOfAccountsId":      row.ChartOfAccountsID.String(),
			"fiscalCalendarId":       row.FiscalCalendarID.String(),
			"rowVersion":             row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createLedger(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	var req ledgerReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code wajib diisi"))
		return
	}
	finOrgID, err := httpx.ParseUUIDParam("financialOrganizationId", req.FinancialOrganizationID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	lt := httpx.DefaultString(req.LedgerType, "Primary")
	if lt != "Primary" && lt != "Statutory" && lt != "Management" && lt != "Consolidation" {
		httpx.WriteError(w, r, httpx.BadRequest("ledgerType harus Primary, Statutory, Management, atau Consolidation"))
		return
	}
	ccy := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(ccy) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf ISO"))
		return
	}
	created, err := s.repo.CreateLedger(r.Context(), scope, coadb.CreateLedgerParams{
		OrganizationID:          scope[0],
		FinancialOrganizationID: finOrgID,
		Code:                    strings.TrimSpace(req.Code),
		LedgerType:              lt,
		CurrencyCode:            ccy,
		CreatedBy:               user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode ledger sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{"id": created.ID.String(), "rowVersion": created.RowVersion})
}

func (s *Server) listLedgers(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListLedgersWithCount(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":                      row.ID.String(),
			"financialOrganizationId": row.FinancialOrganizationID.String(),
			"code":                    row.Code,
			"ledgerType":              row.LedgerType,
			"currencyCode":            row.CurrencyCode,
			"rowVersion":              row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) updateLedger(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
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
	var req struct {
		Code         string `json:"code"`
		LedgerType   string `json:"ledgerType"`
		CurrencyCode string `json:"currencyCode"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code wajib diisi"))
		return
	}
	ledgerType := httpx.DefaultString(req.LedgerType, "Primary")
	currency := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(currency) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 karakter ISO-4217"))
		return
	}

	nextVer, err := s.repo.UpdateLedger(r.Context(), scope, coadb.UpdateLedgerParams{
		ID:           id,
		RowVersion:   rowVer,
		Code:         code,
		LedgerType:   ledgerType,
		CurrencyCode: currency,
		UpdatedBy:    &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, nextVer, map[string]any{
		"id":           id.String(),
		"code":         code,
		"ledgerType":   ledgerType,
		"currencyCode": currency,
		"rowVersion":   nextVer,
	})
}
