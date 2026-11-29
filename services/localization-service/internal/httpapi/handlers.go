// Package httpapi implements Language, Translation, Translation Bundle and
// Locale Format endpoints with RLS scope, optimistic locking and idempotency.
package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// Store abstracts repository operations for handler unit testing.
type Store interface {
	CreateLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.CreateLanguageParams, corr uuid.UUID) (localizationdb.CreateLanguageRow, error)
	GetLanguage(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (localizationdb.LocLanguage, error)
	ListLanguages(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]localizationdb.LocLanguage, int64, error)
	UpdateLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpdateLanguageParams, corr uuid.UUID) (int32, error)

	CreateTranslation(ctx context.Context, scope []uuid.UUID, arg localizationdb.CreateTranslationParams, corr uuid.UUID) (localizationdb.CreateTranslationRow, error)
	GetTranslation(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (localizationdb.LocTranslation, error)
	ListTranslations(ctx context.Context, scope []uuid.UUID, lang, module *string, limit, offset int32) ([]localizationdb.LocTranslation, int64, error)
	UpdateTranslation(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpdateTranslationParams, corr uuid.UUID) (int32, error)
	DeleteTranslation(ctx context.Context, scope []uuid.UUID, arg localizationdb.DeleteTranslationParams, corr uuid.UUID) error
	GetBundle(ctx context.Context, scope []uuid.UUID, languageCode string) (map[string]string, error)

	CreateLocaleFormat(ctx context.Context, scope []uuid.UUID, arg localizationdb.CreateLocaleFormatParams, corr uuid.UUID) (localizationdb.CreateLocaleFormatRow, error)
	GetLocaleFormat(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (localizationdb.LocLocaleFormat, error)
	ListLocaleFormats(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]localizationdb.LocLocaleFormat, int64, error)
	UpdateLocaleFormat(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpdateLocaleFormatParams, corr uuid.UUID) (int32, error)
	DeleteLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.DeleteLanguageParams, corr uuid.UUID) error
	DeleteLocaleFormat(ctx context.Context, scope []uuid.UUID, arg localizationdb.DeleteLocaleFormatParams, corr uuid.UUID) error

	UpsertUserLanguagePreference(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpsertUserLanguagePreferenceParams) (localizationdb.UpsertUserLanguagePreferenceRow, error)
	GetUserLanguagePreference(ctx context.Context, scope []uuid.UUID, orgID, userRef uuid.UUID) (localizationdb.GetUserLanguagePreferenceRow, error)
	UpsertOrganizationLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpsertOrganizationLanguageParams) (localizationdb.UpsertOrganizationLanguageRow, error)
	GetOrganizationLanguage(ctx context.Context, scope []uuid.UUID, orgID, orgRef uuid.UUID) (localizationdb.GetOrganizationLanguageRow, error)
	ListOrganizationLanguages(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]localizationdb.ListOrganizationLanguagesRow, int64, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /languages", s.listLanguages)
	mux.HandleFunc("POST /languages", s.createLanguage)
	mux.HandleFunc("GET /languages/{id}", s.getLanguage)
	mux.HandleFunc("PUT /languages/{id}", s.updateLanguage)
	mux.HandleFunc("DELETE /languages/{id}", s.deleteLanguage)

	mux.HandleFunc("GET /translations", s.listTranslations)
	mux.HandleFunc("POST /translations", s.createTranslation)
	mux.HandleFunc("GET /translations/{id}", s.getTranslation)
	mux.HandleFunc("PUT /translations/{id}", s.updateTranslation)
	mux.HandleFunc("DELETE /translations/{id}", s.deleteTranslation)
	mux.HandleFunc("GET /translation-bundles/{languageCode}", s.getBundle)

	mux.HandleFunc("GET /locale-formats", s.listLocaleFormats)
	mux.HandleFunc("POST /locale-formats", s.createLocaleFormat)
	mux.HandleFunc("GET /locale-formats/{id}", s.getLocaleFormat)
	mux.HandleFunc("PUT /locale-formats/{id}", s.updateLocaleFormat)
	mux.HandleFunc("DELETE /locale-formats/{id}", s.deleteLocaleFormat)

	mux.HandleFunc("GET /user-preferences/{userRef}", s.getUserPreference)
	mux.HandleFunc("PUT /user-preferences/{userRef}", s.upsertUserPreference)

	mux.HandleFunc("GET /organization-languages", s.listOrganizationLanguages)
	mux.HandleFunc("GET /organization-languages/{orgRef}", s.getOrganizationLanguage)
	mux.HandleFunc("PUT /organization-languages/{orgRef}", s.upsertOrganizationLanguage)
}

func requireWrite(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	if scope[0] == uuid.Nil {
		httpx.WriteError(w, r, httpx.Forbidden("system organization cannot be used as active tenant"))
		return nil, uuid.Nil, false
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	if err := httpx.RequirePermission(r, "localization:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, user, true
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	if err := httpx.RequirePermission(r, "localization:read"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	return scope, true
}

func pathID(w http.ResponseWriter, r *http.Request, what string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid "+what+" id"))
		return uuid.Nil, false
	}
	return id, true
}

func queryPtr(r *http.Request, key string) *string {
	if v := strings.TrimSpace(r.URL.Query().Get(key)); v != "" {
		return &v
	}
	return nil
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

var (
	langCodeRe   = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)
	localeCodeRe = regexp.MustCompile(`^[a-z]{2,3}-[A-Z]{2}$`)
)
