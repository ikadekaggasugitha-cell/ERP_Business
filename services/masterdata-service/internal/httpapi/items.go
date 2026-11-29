package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type itemReq struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	ItemType string `json:"itemType"`
	BaseUom  string `json:"baseUom"`
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req itemReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	it := strings.ToLower(strings.TrimSpace(req.ItemType))
	uom := strings.ToUpper(strings.TrimSpace(req.BaseUom))
	if code == "" || name == "" || uom == "" || (it != "stock" && it != "service" && it != "asset") {
		httpx.WriteError(w, r, httpx.BadRequest("code, name, baseUom, dan itemType (stock/service/asset) wajib diisi"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"code": code, "name": name, "itemType": it, "baseUom": uom})
	ev := masterdatadb.InsertOutboxParams{
		AggregateType:  "Item",
		EventType:      "masterdata.item.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreateItemAndEmit(r.Context(), scope, masterdatadb.CreateItemParams{
		OrganizationID: scope[0],
		Code:           code,
		Name:           name,
		ItemType:       it,
		BaseUom:        uom,
		CreatedBy:      actor,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode item sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":         created.ID,
		"code":       code,
		"name":       name,
		"itemType":   it,
		"baseUom":    uom,
		"rowVersion": created.RowVersion,
	})
}

func (s *Server) listItems(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var itPtr *string
	if it := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("itemType"))); it != "" {
		itPtr = &it
	}
	rows, total, err := s.repo.ListItemsWithCount(r.Context(), scope, masterdatadb.ListItemsParams{
		Limit:    limit,
		Offset:   offset,
		ItemType: itPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, item := range rows {
		out = append(out, map[string]any{
			"id":             item.ID,
			"organizationId": item.OrganizationID,
			"code":           item.Code,
			"name":           item.Name,
			"itemType":       item.ItemType,
			"baseUom":        item.BaseUom,
			"rowVersion":     item.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	item, uoms, err := s.repo.GetItemWithUOMs(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	uomOut := make([]map[string]any, 0, len(uoms))
	for _, u := range uoms {
		uomOut = append(uomOut, map[string]any{
			"id":               u.ID,
			"uomCode":          u.UomCode,
			"conversionToBase": platform.FormatNumeric(u.ConversionToBase, 4),
			"isBase":           u.IsBase,
			"rowVersion":       u.RowVersion,
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, item.RowVersion, map[string]any{
		"id":             item.ID,
		"organizationId": item.OrganizationID,
		"code":           item.Code,
		"name":           item.Name,
		"itemType":       item.ItemType,
		"baseUom":        item.BaseUom,
		"rowVersion":     item.RowVersion,
		"uoms":           uomOut,
	})
}

func (s *Server) updateItem(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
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
	var req itemReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	it := strings.ToLower(strings.TrimSpace(req.ItemType))
	uom := strings.ToUpper(strings.TrimSpace(req.BaseUom))
	if name == "" || uom == "" || (it != "stock" && it != "service" && it != "asset") {
		httpx.WriteError(w, r, httpx.BadRequest("name, baseUom, dan itemType (stock/service/asset) wajib valid"))
		return
	}
	existing, _, err := s.repo.GetItemWithUOMs(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system item tidak dapat dimodifikasi"))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version item tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"id": id.String(), "code": existing.Code, "name": name, "itemType": it, "baseUom": uom})
	newVer, err := s.repo.UpdateItemAndEmit(r.Context(), scope, masterdatadb.UpdateItemParams{
		ID:         id,
		RowVersion: ver,
		Name:       name,
		ItemType:   it,
		BaseUom:    uom,
		UpdatedBy:  &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "Item",
		AggregateID:    id,
		EventType:      "masterdata.item.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "item berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":         id,
		"code":       existing.Code,
		"name":       name,
		"itemType":   it,
		"baseUom":    uom,
		"rowVersion": newVer,
	})
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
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
	existing, _, err := s.repo.GetItemWithUOMs(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system item tidak dapat dihapus"))
		return
	}
	n, err := s.repo.DeleteItem(r.Context(), scope, masterdatadb.DeleteItemParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version item tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
