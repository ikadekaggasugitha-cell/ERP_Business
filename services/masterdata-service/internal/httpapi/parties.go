package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func parseNonNegativeNumericDefaultZero(field, raw string) (pgtype.Numeric, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		v = "0"
	}
	num, err := platform.ParseOptionalNumeric(v)
	if err != nil {
		return pgtype.Numeric{}, httpx.BadRequest(field + " bukan angka desimal valid")
	}
	if r := platform.NumericToRat(num); r != nil && r.Sign() < 0 {
		return pgtype.Numeric{}, httpx.BadRequest(field + " tidak boleh negatif")
	}
	return num, nil
}

func parseOptionalUUIDPtr(field, raw string) (*uuid.UUID, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(v)
	if err != nil {
		return nil, httpx.BadRequest(field + " harus UUID valid")
	}
	return &parsed, nil
}

func uuidPtrValue(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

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
	Code             string       `json:"code"`
	Name             string       `json:"name"`
	PartyType        string       `json:"partyType"`
	TaxID            string       `json:"taxId"`
	IsShared         bool         `json:"isShared"`
	CreditLimit      string       `json:"creditLimit"`
	PaymentTermsDays *int32       `json:"paymentTermsDays"`
	CurrencyCode     string       `json:"currencyCode"`
	IsCreditBlocked  bool         `json:"isCreditBlocked"`
	Addresses        []addressReq `json:"addresses"`
}

func partyChangeSnapshot(code, name, partyType string, taxID *string, isShared bool, creditLimit pgtype.Numeric, paymentTermsDays int32, currencyCode string, isCreditBlocked bool) map[string]any {
	return map[string]any{
		"code": code, "name": name, "partyType": partyType, "taxId": taxID,
		"isShared": isShared, "creditLimit": platform.FormatNumeric(creditLimit, 4),
		"paymentTermsDays": paymentTermsDays, "currencyCode": currencyCode, "isCreditBlocked": isCreditBlocked,
	}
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
	creditLimit, err := parseNonNegativeNumericDefaultZero("creditLimit", req.CreditLimit)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	termsDays := int32(30)
	if req.PaymentTermsDays != nil {
		if *req.PaymentTermsDays < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("paymentTermsDays tidak boleh negatif"))
			return
		}
		termsDays = *req.PaymentTermsDays
	}
	currCode := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if currCode == "" {
		currCode = "IDR"
	}
	creditLimitStr := platform.FormatNumeric(creditLimit, 4)
	after := partyChangeSnapshot(code, name, pt, taxID, req.IsShared, creditLimit, termsDays, currCode, req.IsCreditBlocked)
	payload := marshalChangeEvent(map[string]any{
		"code": code, "name": name, "partyType": pt, "taxId": taxID, "isShared": req.IsShared,
		"creditLimit": creditLimitStr, "paymentTermsDays": termsDays, "currencyCode": currCode, "isCreditBlocked": req.IsCreditBlocked,
	}, "I", nil, after)
	ev := masterdatadb.InsertOutboxParams{
		AggregateType:  "Party",
		EventType:      "masterdata.party.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreatePartyAndEmit(r.Context(), scope, masterdatadb.CreatePartyParams{
		OrganizationID:   scope[0],
		Code:             code,
		Name:             name,
		PartyType:        pt,
		TaxID:            taxID,
		IsShared:         req.IsShared,
		CreditLimit:      creditLimit,
		PaymentTermsDays: termsDays,
		CurrencyCode:     currCode,
		IsCreditBlocked:  req.IsCreditBlocked,
		CreatedBy:        actor,
	}, addrs, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode party sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":               created.ID,
		"code":             code,
		"name":             name,
		"partyType":        pt,
		"creditLimit":      creditLimitStr,
		"paymentTermsDays": termsDays,
		"currencyCode":     currCode,
		"isCreditBlocked":  req.IsCreditBlocked,
		"rowVersion":       created.RowVersion,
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
			"id":               p.ID,
			"organizationId":   p.OrganizationID,
			"code":             p.Code,
			"name":             p.Name,
			"partyType":        p.PartyType,
			"taxId":            p.TaxID,
			"isShared":         p.IsShared,
			"creditLimit":      platform.FormatNumeric(p.CreditLimit, 4),
			"paymentTermsDays": p.PaymentTermsDays,
			"currencyCode":     p.CurrencyCode,
			"isCreditBlocked":  p.IsCreditBlocked,
			"rowVersion":       p.RowVersion,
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
		"id":               p.ID,
		"organizationId":   p.OrganizationID,
		"code":             p.Code,
		"name":             p.Name,
		"partyType":        p.PartyType,
		"taxId":            p.TaxID,
		"isShared":         p.IsShared,
		"creditLimit":      platform.FormatNumeric(p.CreditLimit, 4),
		"paymentTermsDays": p.PaymentTermsDays,
		"currencyCode":     p.CurrencyCode,
		"isCreditBlocked":  p.IsCreditBlocked,
		"rowVersion":       p.RowVersion,
		"addresses":        addrOut,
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
	creditLimit := existing.CreditLimit
	if strings.TrimSpace(req.CreditLimit) != "" {
		creditLimit, err = parseNonNegativeNumericDefaultZero("creditLimit", req.CreditLimit)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	termsDays := existing.PaymentTermsDays
	if req.PaymentTermsDays != nil {
		if *req.PaymentTermsDays < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("paymentTermsDays tidak boleh negatif"))
			return
		}
		termsDays = *req.PaymentTermsDays
	}
	currCode := existing.CurrencyCode
	if c := strings.ToUpper(strings.TrimSpace(req.CurrencyCode)); c != "" {
		currCode = c
	}
	if currCode == "" {
		currCode = "IDR"
	}
	creditLimitStr := platform.FormatNumeric(creditLimit, 4)
	before := partyChangeSnapshot(existing.Code, existing.Name, existing.PartyType, existing.TaxID, existing.IsShared, existing.CreditLimit, existing.PaymentTermsDays, existing.CurrencyCode, existing.IsCreditBlocked)
	after := partyChangeSnapshot(existing.Code, name, pt, taxID, req.IsShared, creditLimit, termsDays, currCode, req.IsCreditBlocked)
	payload := marshalChangeEvent(map[string]any{
		"code": existing.Code, "name": name, "partyType": pt, "taxId": taxID, "isShared": req.IsShared,
		"creditLimit": creditLimitStr, "paymentTermsDays": termsDays, "currencyCode": currCode, "isCreditBlocked": req.IsCreditBlocked,
	}, "U", before, after)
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
		ID:               id,
		RowVersion:       ver,
		Name:             name,
		PartyType:        pt,
		TaxID:            taxID,
		IsShared:         req.IsShared,
		CreditLimit:      creditLimit,
		PaymentTermsDays: termsDays,
		CurrencyCode:     currCode,
		IsCreditBlocked:  req.IsCreditBlocked,
		UpdatedBy:        &actor,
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
		"id":               id,
		"code":             existing.Code,
		"name":             name,
		"partyType":        pt,
		"creditLimit":      creditLimitStr,
		"paymentTermsDays": termsDays,
		"currencyCode":     currCode,
		"isCreditBlocked":  req.IsCreditBlocked,
		"rowVersion":       newVer,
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
	before := partyChangeSnapshot(existing.Code, existing.Name, existing.PartyType, existing.TaxID, existing.IsShared, existing.CreditLimit, existing.PaymentTermsDays, existing.CurrencyCode, existing.IsCreditBlocked)
	payload := marshalChangeEvent(map[string]any{
		"code": existing.Code, "name": existing.Name, "partyType": existing.PartyType, "taxId": existing.TaxID,
		"isShared": existing.IsShared, "creditLimit": platform.FormatNumeric(existing.CreditLimit, 4),
		"paymentTermsDays": existing.PaymentTermsDays, "currencyCode": existing.CurrencyCode, "isCreditBlocked": existing.IsCreditBlocked,
	}, "D", before, nil)
	n, err := s.repo.DeletePartyAndEmit(r.Context(), scope, masterdatadb.DeletePartyParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "Party",
		AggregateID:    id,
		EventType:      "masterdata.party.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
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
