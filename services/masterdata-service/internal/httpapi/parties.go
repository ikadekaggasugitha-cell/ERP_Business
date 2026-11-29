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

type addressReq struct {
	AddressType   string  `json:"addressType"`
	Line1         string  `json:"line1"`
	Line2         *string `json:"line2"`
	City          *string `json:"city"`
	StateProvince *string `json:"stateProvince"`
	PostalCode    *string `json:"postalCode"`
	CountryCode   *string `json:"countryCode"`
	IsPrimary     bool    `json:"isPrimary"`
}

type partyReq struct {
	Code      string       `json:"code"`
	Name      string       `json:"name"`
	PartyType string       `json:"partyType"`
	TaxID     string       `json:"taxId"`
	IsShared  bool         `json:"isShared"`
	Addresses []addressReq `json:"addresses"`
}

func (s *Server) createParty(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req partyReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	pt := strings.ToLower(strings.TrimSpace(req.PartyType))
	if code == "" || name == "" || (pt != "customer" && pt != "vendor" && pt != "both") {
		httpx.WriteError(w, r, httpx.BadRequest("code, name, dan partyType (customer/vendor/both) wajib diisi"))
		return
	}
	addrs := make([]masterdatadb.CreatePartyAddressParams, 0, len(req.Addresses))
	for _, a := range req.Addresses {
		if strings.TrimSpace(a.Line1) == "" {
			httpx.WriteError(w, r, httpx.BadRequest("line1 alamat wajib diisi"))
			return
		}
		at := strings.TrimSpace(a.AddressType)
		if at == "" {
			at = "billing"
		}
		addrs = append(addrs, masterdatadb.CreatePartyAddressParams{
			AddressType:   at,
			Line1:         strings.TrimSpace(a.Line1),
			Line2:         a.Line2,
			City:          a.City,
			StateProvince: a.StateProvince,
			PostalCode:    a.PostalCode,
			CountryCode:   a.CountryCode,
			IsPrimary:     a.IsPrimary,
		})
	}
	var taxID *string
	if t := strings.TrimSpace(req.TaxID); t != "" {
		taxID = &t
	}
	payload, _ := json.Marshal(map[string]any{"code": code, "name": name, "partyType": pt, "taxId": taxID, "isShared": req.IsShared})
	ev := masterdatadb.InsertOutboxParams{
		AggregateType:  "Party",
		EventType:      "masterdata.party.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreatePartyAndEmit(r.Context(), scope, masterdatadb.CreatePartyParams{
		OrganizationID: scope[0],
		Code:           code,
		Name:           name,
		PartyType:      pt,
		TaxID:          taxID,
		IsShared:       req.IsShared,
		CreatedBy:      actor,
	}, addrs, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode party sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":         created.ID,
		"code":       code,
		"name":       name,
		"partyType":  pt,
		"rowVersion": created.RowVersion,
	})
}

func (s *Server) listParties(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var ptPtr *string
	if pt := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("partyType"))); pt != "" {
		ptPtr = &pt
	}
	rows, total, err := s.repo.ListPartiesWithCount(r.Context(), scope, masterdatadb.ListPartiesParams{
		Limit:     limit,
		Offset:    offset,
		PartyType: ptPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, map[string]any{
			"id":             p.ID,
			"organizationId": p.OrganizationID,
			"code":           p.Code,
			"name":           p.Name,
			"partyType":      p.PartyType,
			"taxId":          p.TaxID,
			"isShared":       p.IsShared,
			"rowVersion":     p.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getParty(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, addrs, err := s.repo.GetPartyWithAddresses(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	addrOut := make([]map[string]any, 0, len(addrs))
	for _, a := range addrs {
		addrOut = append(addrOut, map[string]any{
			"id":            a.ID,
			"addressType":   a.AddressType,
			"line1":         a.Line1,
			"line2":         a.Line2,
			"city":          a.City,
			"stateProvince": a.StateProvince,
			"postalCode":    a.PostalCode,
			"countryCode":   a.CountryCode,
			"isPrimary":     a.IsPrimary,
			"rowVersion":    a.RowVersion,
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, p.RowVersion, map[string]any{
		"id":             p.ID,
		"organizationId": p.OrganizationID,
		"code":           p.Code,
		"name":           p.Name,
		"partyType":      p.PartyType,
		"taxId":          p.TaxID,
		"isShared":       p.IsShared,
		"rowVersion":     p.RowVersion,
		"addresses":      addrOut,
	})
}

func (s *Server) updateParty(w http.ResponseWriter, r *http.Request) {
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
	var req partyReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	pt := strings.ToLower(strings.TrimSpace(req.PartyType))
	if name == "" || (pt != "customer" && pt != "vendor" && pt != "both") {
		httpx.WriteError(w, r, httpx.BadRequest("name dan partyType (customer/vendor/both) wajib valid"))
		return
	}
	existing, _, err := s.repo.GetPartyWithAddresses(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system party tidak dapat dimodifikasi"))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version party tidak cocok"))
		return
	}
	taxID := existing.TaxID
	if t := strings.TrimSpace(req.TaxID); t != "" {
		taxID = &t
	}
	payload, _ := json.Marshal(map[string]any{"code": existing.Code, "name": name, "partyType": pt, "taxId": taxID, "isShared": req.IsShared})
	corr := httpx.CorrelationUUID(r)
	evUpsert := masterdatadb.InsertOutboxParams{
		AggregateType:  "Party",
		AggregateID:    id,
		EventType:      "masterdata.party.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  corr,
	}
	newVer, err := s.repo.UpdatePartyAndEmit(r.Context(), scope, masterdatadb.UpdatePartyParams{
		ID:         id,
		RowVersion: ver,
		Name:       name,
		PartyType:  pt,
		TaxID:      taxID,
		IsShared:   req.IsShared,
		UpdatedBy:  &actor,
	}, evUpsert)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "party berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":         id,
		"code":       existing.Code,
		"name":       name,
		"partyType":  pt,
		"rowVersion": newVer,
	})
}

func (s *Server) deleteParty(w http.ResponseWriter, r *http.Request) {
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
	existing, _, err := s.repo.GetPartyWithAddresses(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system party tidak dapat dihapus"))
		return
	}
	n, err := s.repo.DeleteParty(r.Context(), scope, masterdatadb.DeletePartyParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version party tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
