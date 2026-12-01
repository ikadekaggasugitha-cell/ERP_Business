package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) createChart(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	var req chartReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	st := req.Structure
	if len(st) == 0 {
		st = []byte(`{}`)
	} else if !json.Valid(st) {
		httpx.WriteError(w, r, httpx.BadRequest("structure harus JSON valid"))
		return
	}
	created, err := s.repo.CreateChartOfAccounts(r.Context(), scope, coadb.CreateChartOfAccountsParams{
		OrganizationID: scope[0],
		Code:           strings.TrimSpace(req.Code),
		Name:           strings.TrimSpace(req.Name),
		Structure:      st,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode chart of accounts sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":         created.ID.String(),
		"code":       strings.TrimSpace(req.Code),
		"name":       strings.TrimSpace(req.Name),
		"rowVersion": created.RowVersion,
	})
}

func (s *Server) listCharts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListChartsWithCount(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":         row.ID.String(),
			"code":       row.Code,
			"name":       row.Name,
			"structure":  json.RawMessage(row.Structure),
			"rowVersion": row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) getChart(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	c, err := s.repo.GetChartOfAccounts(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, c.RowVersion, map[string]any{
		"id":         c.ID.String(),
		"code":       c.Code,
		"name":       c.Name,
		"structure":  json.RawMessage(c.Structure),
		"rowVersion": c.RowVersion,
	})
}

func (s *Server) updateChart(w http.ResponseWriter, r *http.Request) {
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
	var req chartReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name wajib diisi"))
		return
	}
	st := req.Structure
	if len(st) == 0 {
		existing, err := s.repo.GetChartOfAccounts(r.Context(), scope, id)
		if err != nil {
			httpx.WriteError(w, r, httpx.MapDBError(err, ""))
			return
		}
		st = existing.Structure
		if len(st) == 0 {
			st = []byte(`{}`)
		}
	} else if !json.Valid(st) {
		httpx.WriteError(w, r, httpx.BadRequest("structure harus JSON valid"))
		return
	}
	newVer, err := s.repo.UpdateChartOfAccounts(r.Context(), scope, coadb.UpdateChartOfAccountsParams{
		ID:         id,
		RowVersion: rowVer,
		Name:       strings.TrimSpace(req.Name),
		Structure:  st,
		UpdatedBy:  &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{"id": id.String(), "name": strings.TrimSpace(req.Name), "rowVersion": newVer})
}

func (s *Server) deleteChart(w http.ResponseWriter, r *http.Request) {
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
	n, err := s.repo.DeleteChartOfAccounts(r.Context(), scope, coadb.DeleteChartOfAccountsParams{ID: id, RowVersion: rowVer, UpdatedBy: &user})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau data tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
