package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/user-service/internal/userdb"
)

type tableVariantReq struct {
	TableKey  string          `json:"tableKey"`
	Name      string          `json:"name"`
	Filters   json.RawMessage `json:"filters"`
	Columns   json.RawMessage `json:"columns"`
	Sort      json.RawMessage `json:"sort"`
	IsDefault bool            `json:"isDefault"`
}

func normalizeTableVariantJSON(field string, raw json.RawMessage, want byte, fallback string) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []byte(fallback), nil
	}
	if trimmed[0] != want {
		return nil, httpx.BadRequest(field + " format tidak valid")
	}
	return append([]byte(nil), trimmed...), nil
}

func parseTableVariantReq(req tableVariantReq, requireTableKey bool) (tableKey, name string, filters, columns, sort []byte, err error) {
	tableKey = strings.TrimSpace(req.TableKey)
	name = strings.TrimSpace(req.Name)
	if (requireTableKey && tableKey == "") || name == "" {
		return "", "", nil, nil, nil, httpx.BadRequest("tableKey dan name wajib diisi")
	}
	if utf8.RuneCountInString(tableKey) > 100 || utf8.RuneCountInString(name) > 120 {
		return "", "", nil, nil, nil, httpx.BadRequest("tableKey maksimal 100 dan name maksimal 120 karakter")
	}
	if filters, err = normalizeTableVariantJSON("filters", req.Filters, '{', "{}"); err != nil {
		return "", "", nil, nil, nil, err
	}
	if columns, err = normalizeTableVariantJSON("columns", req.Columns, '[', "[]"); err != nil {
		return "", "", nil, nil, nil, err
	}
	if sort, err = normalizeTableVariantJSON("sort", req.Sort, '[', "[]"); err != nil {
		return "", "", nil, nil, nil, err
	}
	return tableKey, name, filters, columns, sort, nil
}

func tableVariantDTO(v userdb.UsrTableVariant) map[string]any {
	return map[string]any{
		"id":             v.ID,
		"organizationId": v.OrganizationID,
		"userRef":        v.UserRef,
		"tableKey":       v.TableKey,
		"name":           v.Name,
		"filters":        json.RawMessage(v.Filters),
		"columns":        json.RawMessage(v.Columns),
		"sort":           json.RawMessage(v.Sort),
		"isDefault":      v.IsDefault,
		"rowVersion":     v.RowVersion,
		"createdAt":      v.CreatedAt.Time,
		"updatedAt":      v.UpdatedAt.Time,
	}
}

func (s *Server) listTableVariants(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "user:read")
	if !ok {
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var tableKey *string
	if tk := strings.TrimSpace(r.URL.Query().Get("tableKey")); tk != "" {
		tableKey = &tk
	}
	rows, err := s.repo.ListTableVariants(r.Context(), scope, actor, tableKey)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, tableVariantDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(1, len(out)), len(out)),
	})
}

func (s *Server) createTableVariant(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "user:write")
	if !ok {
		return
	}
	var req tableVariantReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	tableKey, name, filters, columns, sort, err := parseTableVariantReq(req, true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.CreateTableVariant(r.Context(), scope, userdb.CreateTableVariantParams{
		OrganizationID: scope[0],
		UserRef:        actor,
		TableKey:       tableKey,
		Name:           name,
		Filters:        filters,
		Columns:        columns,
		Sort:           sort,
		IsDefault:      req.IsDefault,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nama view sudah dipakai untuk tabel ini"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, row.RowVersion, tableVariantDTO(row))
}

func (s *Server) updateTableVariant(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "user:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req tableVariantReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetTableVariant(r.Context(), scope, actor, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("table variant tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version table variant tidak cocok"))
		return
	}
	tableKey, name, filters, columns, sort, err := parseTableVariantReq(req, false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if tableKey != "" && tableKey != existing.TableKey {
		httpx.WriteError(w, r, httpx.BadRequest("tableKey tidak dapat diubah"))
		return
	}
	row, err := s.repo.UpdateTableVariant(r.Context(), scope, userdb.UpdateTableVariantParams{
		ID:             id,
		OrganizationID: scope[0],
		UserRef:        actor,
		Name:           name,
		Filters:        filters,
		Columns:        columns,
		Sort:           sort,
		IsDefault:      req.IsDefault,
		UpdatedBy:      &actor,
		RowVersion:     ver,
	}, existing.TableKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "table variant berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "nama view sudah dipakai untuk tabel ini"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, tableVariantDTO(row))
}

func (s *Server) deleteTableVariant(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "user:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if _, err := s.repo.GetTableVariant(r.Context(), scope, actor, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("table variant tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	n, err := s.repo.DeleteTableVariant(r.Context(), scope, userdb.DeleteTableVariantParams{
		ID:             id,
		OrganizationID: scope[0],
		UserRef:        actor,
		RowVersion:     ver,
		UpdatedBy:      &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version table variant tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
