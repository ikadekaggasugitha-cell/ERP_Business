package httpapi

import (
	"net/http"
	"strings"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) listTranslations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListTranslations(r.Context(), scope, queryPtr(r, "languageCode"), queryPtr(r, "module"), limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	data := make([]translationResp, 0, len(rows))
	for _, row := range rows {
		data = append(data, translationDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: data, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createTranslation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req translationReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	req.LanguageCode = strings.TrimSpace(req.LanguageCode)
	req.ResourceKey = strings.TrimSpace(req.ResourceKey)
	if !langCodeRe.MatchString(req.LanguageCode) || req.ResourceKey == "" || len(req.ResourceKey) > 200 || strings.TrimSpace(req.ResourceValue) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("languageCode, resourceKey (<=200 chars) and resourceValue are required"))
		return
	}
	created, err := s.repo.CreateTranslation(r.Context(), scope, localizationdb.CreateTranslationParams{
		OrganizationID: scope[0], LanguageCode: req.LanguageCode, ResourceKey: req.ResourceKey,
		ResourceValue: req.ResourceValue, Module: req.Module, CreatedBy: user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, translationResp{
		ID: created.ID, LanguageCode: req.LanguageCode, ResourceKey: req.ResourceKey,
		ResourceValue: req.ResourceValue, Module: req.Module, RowVersion: created.RowVersion,
	})
}

func (s *Server) getTranslation(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	id, ok := pathID(w, r, "translation")
	if !ok {
		return
	}
	row, err := s.repo.GetTranslation(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, translationDTO(row))
}

func (s *Server) updateTranslation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "translation")
	if !ok {
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req translationReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.ResourceValue) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("resourceValue is required"))
		return
	}
	next, err := s.repo.UpdateTranslation(r.Context(), scope, localizationdb.UpdateTranslationParams{
		ID: id, RowVersion: rowVer, ResourceValue: req.ResourceValue, Module: req.Module, UpdatedBy: &user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, next, map[string]any{"rowVersion": next})
}

func (s *Server) deleteTranslation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "translation")
	if !ok {
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.repo.DeleteTranslation(r.Context(), scope, localizationdb.DeleteTranslationParams{ID: id, RowVersion: rowVer, UpdatedBy: &user}, httpx.CorrelationUUID(r)); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getBundle(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	code := r.PathValue("languageCode")
	if !langCodeRe.MatchString(code) {
		httpx.WriteError(w, r, httpx.BadRequest("invalid language code"))
		return
	}
	bundle, err := s.repo.GetBundle(r.Context(), scope, code)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"languageCode": code, "entries": bundle, "count": len(bundle)})
}
