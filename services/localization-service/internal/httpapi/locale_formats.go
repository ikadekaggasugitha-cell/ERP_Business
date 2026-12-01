package httpapi

import (
	"net/http"
	"strings"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func formatsValid(req localeFormatReq) bool {
	return strings.TrimSpace(req.DateFormat) != "" && strings.TrimSpace(req.NumberFormat) != "" && strings.TrimSpace(req.CurrencyFormat) != ""
}

func (s *Server) listLocaleFormats(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListLocaleFormats(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	data := make([]localeFormatResp, 0, len(rows))
	for _, row := range rows {
		data = append(data, localeFormatDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: data, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createLocaleFormat(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req localeFormatReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	req.LocaleCode = strings.TrimSpace(req.LocaleCode)
	if !localeCodeRe.MatchString(req.LocaleCode) {
		httpx.WriteError(w, r, httpx.BadRequest("localeCode must look like id-ID or en-US"))
		return
	}
	if !formatsValid(req) {
		httpx.WriteError(w, r, httpx.BadRequest("dateFormat, numberFormat and currencyFormat are required"))
		return
	}
	created, err := s.repo.CreateLocaleFormat(r.Context(), scope, localizationdb.CreateLocaleFormatParams{
		OrganizationID: scope[0], LocaleCode: req.LocaleCode, DateFormat: req.DateFormat,
		NumberFormat: req.NumberFormat, CurrencyFormat: req.CurrencyFormat, CreatedBy: user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, localeFormatResp{
		ID: created.ID, LocaleCode: req.LocaleCode, DateFormat: req.DateFormat, NumberFormat: req.NumberFormat,
		CurrencyFormat: req.CurrencyFormat, RowVersion: created.RowVersion,
	})
}

func (s *Server) getLocaleFormat(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	id, ok := pathID(w, r, "locale format")
	if !ok {
		return
	}
	row, err := s.repo.GetLocaleFormat(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, localeFormatDTO(row))
}

func (s *Server) updateLocaleFormat(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "locale format")
	if !ok {
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req localeFormatReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !formatsValid(req) {
		httpx.WriteError(w, r, httpx.BadRequest("dateFormat, numberFormat and currencyFormat are required"))
		return
	}
	next, err := s.repo.UpdateLocaleFormat(r.Context(), scope, localizationdb.UpdateLocaleFormatParams{
		ID: id, RowVersion: rowVer, DateFormat: req.DateFormat, NumberFormat: req.NumberFormat,
		CurrencyFormat: req.CurrencyFormat, UpdatedBy: &user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, next, map[string]any{"rowVersion": next})
}

func (s *Server) deleteLocaleFormat(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "locale format")
	if !ok {
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.repo.DeleteLocaleFormat(r.Context(), scope, localizationdb.DeleteLocaleFormatParams{
		ID: id, RowVersion: rowVer, UpdatedBy: &user,
	}, httpx.CorrelationUUID(r)); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
