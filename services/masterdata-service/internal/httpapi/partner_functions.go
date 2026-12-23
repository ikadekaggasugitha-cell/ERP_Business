package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type partyRoleReq struct {
	RoleCode string `json:"roleCode"`
}

type partnerFunctionReq struct {
	FunctionCode string `json:"functionCode"`
	PartnerID    string `json:"partnerId"`
	IsDefault    bool   `json:"isDefault"`
}

func partyRolePayload(partyID uuid.UUID, roleCode string) map[string]any {
	return map[string]any{"partyId": partyID.String(), "roleCode": roleCode}
}

func partnerFunctionPayload(partyID uuid.UUID, functionCode string, partnerID uuid.UUID, isDefault bool) map[string]any {
	return map[string]any{
		"partyId":      partyID.String(),
		"functionCode": functionCode,
		"partnerId":    partnerID.String(),
		"isDefault":    isDefault,
	}
}

func (s *Server) assignPartyRole(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	partyID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req partyRoleReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	roleCode := strings.ToUpper(strings.TrimSpace(req.RoleCode))
	if !repository.ValidPartyRoleCode(roleCode) {
		httpx.WriteError(w, r, httpx.BadRequest("roleCode harus CUSTOMER, VENDOR, EMPLOYEE, atau BANK"))
		return
	}
	payload, _ := json.Marshal(partyRolePayload(partyID, roleCode))
	created, err := s.repo.CreatePartyRoleAndEmit(r.Context(), scope, masterdatadb.CreatePartyRoleParams{
		OrganizationID: scope[0],
		PartyID:        partyID,
		RoleCode:       roleCode,
		CreatedBy:      actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "PartyRole",
		EventType:      "masterdata.party_role.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, repository.ErrPartyNotFound) {
			httpx.WriteError(w, r, httpx.NotFound("party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "role sudah diberikan ke party ini"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":             created.ID,
		"organizationId": scope[0],
		"partyId":        partyID,
		"roleCode":       roleCode,
		"rowVersion":     created.RowVersion,
	})
}

func (s *Server) listPartyRoles(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	partyID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListPartyRoles(r.Context(), scope, partyID)
	if err != nil {
		if errors.Is(err, repository.ErrPartyNotFound) {
			httpx.WriteError(w, r, httpx.NotFound("party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID,
			"organizationId": row.OrganizationID,
			"partyId":        row.PartyID,
			"roleCode":       row.RoleCode,
			"rowVersion":     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) deletePartyRole(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	partyID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	roleID, err := httpx.ParseUUIDParam("roleId", r.PathValue("roleId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetPartyRole(r.Context(), scope, roleID)
	if err != nil || existing.PartyID != partyID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("role party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version role party tidak cocok"))
		return
	}
	payloadMap := partyRolePayload(existing.PartyID, existing.RoleCode)
	payloadMap["id"] = existing.ID
	payloadMap["deleted"] = true
	payload, _ := json.Marshal(payloadMap)
	n, err := s.repo.DeletePartyRoleAndEmit(r.Context(), scope, masterdatadb.DeletePartyRoleParams{
		ID:         roleID,
		PartyID:    partyID,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "PartyRole",
		EventType:      "masterdata.party_role.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version role party tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createPartnerFunction(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	partyID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req partnerFunctionReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	functionCode := strings.ToUpper(strings.TrimSpace(req.FunctionCode))
	if !repository.ValidPartnerFunctionCode(functionCode) {
		httpx.WriteError(w, r, httpx.BadRequest("functionCode harus SOLD_TO, SHIP_TO, BILL_TO, atau PAYER"))
		return
	}
	partnerID, err := httpx.ParseUUIDParam("partnerId", req.PartnerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	payload, _ := json.Marshal(partnerFunctionPayload(partyID, functionCode, partnerID, req.IsDefault))
	created, err := s.repo.CreatePartnerFunctionAndEmit(r.Context(), scope, masterdatadb.CreatePartnerFunctionParams{
		OrganizationID: scope[0],
		PartyID:        partyID,
		FunctionCode:   functionCode,
		PartnerID:      partnerID,
		IsDefault:      req.IsDefault,
		CreatedBy:      actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "PartnerFunction",
		EventType:      "masterdata.partner_function.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, repository.ErrPartyNotFound) {
			httpx.WriteError(w, r, httpx.NotFound("party atau partner tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "partner function sudah terdaftar untuk party ini"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":             created.ID,
		"organizationId": scope[0],
		"partyId":        partyID,
		"functionCode":   functionCode,
		"partnerId":      partnerID,
		"isDefault":      req.IsDefault,
		"rowVersion":     created.RowVersion,
	})
}

func (s *Server) listPartnerFunctions(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	partyID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var functionCodePtr *string
	if raw := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("functionCode"))); raw != "" {
		if !repository.ValidPartnerFunctionCode(raw) {
			httpx.WriteError(w, r, httpx.BadRequest("functionCode harus SOLD_TO, SHIP_TO, BILL_TO, atau PAYER"))
			return
		}
		functionCodePtr = &raw
	}
	rows, err := s.repo.ListPartnerFunctions(r.Context(), scope, masterdatadb.ListPartnerFunctionsParams{
		PartyID:      partyID,
		FunctionCode: functionCodePtr,
	})
	if err != nil {
		if errors.Is(err, repository.ErrPartyNotFound) {
			httpx.WriteError(w, r, httpx.NotFound("party tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":               row.ID,
			"organizationId":   row.OrganizationID,
			"partyId":          row.PartyID,
			"functionCode":     row.FunctionCode,
			"partnerId":        row.PartnerID,
			"partnerCode":      row.PartnerCode,
			"partnerName":      row.PartnerName,
			"partnerPartyType": row.PartnerPartyType,
			"isDefault":        row.IsDefault,
			"rowVersion":       row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) deletePartnerFunction(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	partyID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	functionID, err := httpx.ParseUUIDParam("functionId", r.PathValue("functionId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetPartnerFunction(r.Context(), scope, functionID)
	if err != nil || existing.PartyID != partyID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("partner function tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version partner function tidak cocok"))
		return
	}
	payloadMap := partnerFunctionPayload(existing.PartyID, existing.FunctionCode, existing.PartnerID, existing.IsDefault)
	payloadMap["id"] = existing.ID
	payloadMap["deleted"] = true
	payload, _ := json.Marshal(payloadMap)
	n, err := s.repo.DeletePartnerFunctionAndEmit(r.Context(), scope, masterdatadb.DeletePartnerFunctionParams{
		ID:         functionID,
		PartyID:    partyID,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "PartnerFunction",
		EventType:      "masterdata.partner_function.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version partner function tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
