package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) listLanguages(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListLanguages(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	data := make([]languageResp, 0, len(rows))
	for _, row := range rows {
		data = append(data, languageDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: data, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createLanguage(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req languageReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	req.Code = strings.TrimSpace(req.Code)
	if !langCodeRe.MatchString(req.Code) {
		httpx.WriteError(w, r, httpx.BadRequest("code must be a language tag such as en or id"))
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name is required"))
		return
	}
	active, fallback := boolOr(req.IsActive, true), boolOr(req.IsFallback, false)
	if fallback && !active {
		httpx.WriteError(w, r, httpx.Unprocessable("INACTIVE_FALLBACK", "fallback language must be active"))
		return
	}
	created, err := s.repo.CreateLanguage(r.Context(), scope, localizationdb.CreateLanguageParams{
		OrganizationID: scope[0], Code: req.Code, Name: strings.TrimSpace(req.Name),
		IsActive: active, IsFallback: fallback, CreatedBy: user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, languageResp{
		ID: created.ID, Code: req.Code, Name: strings.TrimSpace(req.Name), IsActive: active, IsFallback: fallback, RowVersion: created.RowVersion,
	})
}

func (s *Server) getLanguage(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	id, ok := pathID(w, r, "language")
	if !ok {
		return
	}
	row, err := s.repo.GetLanguage(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, languageDTO(row))
}

func (s *Server) updateLanguage(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "language")
	if !ok {
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req languageReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name is required"))
		return
	}
	active, fallback := boolOr(req.IsActive, true), boolOr(req.IsFallback, false)
	if fallback && !active {
		httpx.WriteError(w, r, httpx.Unprocessable("INACTIVE_FALLBACK", "fallback language must be active"))
		return
	}
	next, err := s.repo.UpdateLanguage(r.Context(), scope, localizationdb.UpdateLanguageParams{
		ID: id, RowVersion: rowVer, Name: strings.TrimSpace(req.Name), IsActive: active, IsFallback: fallback, UpdatedBy: &user,
	}, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, next, map[string]any{"rowVersion": next})
}

func (s *Server) deleteLanguage(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "language")
	if !ok {
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.repo.DeleteLanguage(r.Context(), scope, localizationdb.DeleteLanguageParams{
		ID: id, RowVersion: rowVer, UpdatedBy: &user,
	}, httpx.CorrelationUUID(r)); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getUserPreference(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	userRef, err := uuid.Parse(r.PathValue("userRef"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid userRef"))
		return
	}
	row, err := s.repo.GetUserLanguagePreference(r.Context(), scope, scope[0], userRef)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id": row.ID, "userRef": row.UserRef, "languageCode": row.LanguageCode, "rowVersion": row.RowVersion,
	})
}

func (s *Server) upsertUserPreference(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	userRef, err := uuid.Parse(r.PathValue("userRef"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid userRef"))
		return
	}
	var req struct {
		LanguageCode string `json:"languageCode"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	req.LanguageCode = strings.TrimSpace(req.LanguageCode)
	if !langCodeRe.MatchString(req.LanguageCode) {
		httpx.WriteError(w, r, httpx.BadRequest("languageCode must be a valid BCP-47 code"))
		return
	}
	row, err := s.repo.UpsertUserLanguagePreference(r.Context(), scope, localizationdb.UpsertUserLanguagePreferenceParams{
		OrganizationID: scope[0], UserRef: userRef, LanguageCode: req.LanguageCode, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id": row.ID, "userRef": row.UserRef, "languageCode": row.LanguageCode, "rowVersion": row.RowVersion,
	})
}

func (s *Server) listOrganizationLanguages(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListOrganizationLanguages(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		data = append(data, map[string]any{
			"id": row.ID, "organizationRef": row.OrganizationRef, "defaultLanguageCode": row.DefaultLanguageCode, "rowVersion": row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: data, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) getOrganizationLanguage(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "localization:read")
	if !ok {
		return
	}
	orgRef, err := uuid.Parse(r.PathValue("orgRef"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid orgRef"))
		return
	}
	row, err := s.repo.GetOrganizationLanguage(r.Context(), scope, scope[0], orgRef)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id": row.ID, "organizationRef": row.OrganizationRef, "defaultLanguageCode": row.DefaultLanguageCode, "rowVersion": row.RowVersion,
	})
}

func (s *Server) upsertOrganizationLanguage(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	orgRef, err := uuid.Parse(r.PathValue("orgRef"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid orgRef"))
		return
	}
	var req struct {
		DefaultLanguageCode string `json:"defaultLanguageCode"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	req.DefaultLanguageCode = strings.TrimSpace(req.DefaultLanguageCode)
	if !langCodeRe.MatchString(req.DefaultLanguageCode) {
		httpx.WriteError(w, r, httpx.BadRequest("defaultLanguageCode must be a valid BCP-47 code"))
		return
	}
	row, err := s.repo.UpsertOrganizationLanguage(r.Context(), scope, localizationdb.UpsertOrganizationLanguageParams{
		OrganizationID: scope[0], OrganizationRef: orgRef, DefaultLanguageCode: req.DefaultLanguageCode, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id": row.ID, "organizationRef": row.OrganizationRef, "defaultLanguageCode": row.DefaultLanguageCode, "rowVersion": row.RowVersion,
	})
}
