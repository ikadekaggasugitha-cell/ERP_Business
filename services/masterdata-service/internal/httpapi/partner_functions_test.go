package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func decodeBodyMap(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decode response: %v body=%s", err, string(body))
	}
	return out
}

func TestPartyRoleLifecycle(t *testing.T) {
	store := &fakeMDStore{}
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)
	partyID := uuid.MustParse("10000000-0000-0000-0000-000000000031")
	hdrs := mdHdrs("masterdata:read,masterdata:write")

	if rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/roles", map[string]any{"roleCode": "CUSTOMER"}, mdHdrs("masterdata:read")); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without masterdata:write, got %d", rr.Code)
	}

	if rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/roles", map[string]any{"roleCode": "ALIEN"}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid roleCode, got %d body=%s", rr.Code, rr.Body.String())
	}

	rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/roles", map[string]any{"roleCode": " customer "}, hdrs)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on assign role, got %d body=%s", rr.Code, rr.Body.String())
	}
	if store.lastRoleIn.RoleCode != "CUSTOMER" || store.lastRoleIn.PartyID != partyID {
		t.Fatalf("unexpected persisted role: %+v", store.lastRoleIn)
	}
	if len(store.roleEvents) != 1 || store.roleEvents[0].EventType != "masterdata.party_role.upserted" || store.roleEvents[0].AggregateType != "PartyRole" {
		t.Fatalf("unexpected role outbox events: %+v", store.roleEvents)
	}
	roleID, err := uuid.Parse(decodeBodyMap(t, rr.Body.Bytes())["id"].(string))
	if err != nil {
		t.Fatalf("parse role id: %v", err)
	}
	if etag := rr.Header().Get("ETag"); etag != `"1"` {
		t.Fatalf("expected ETag \"1\", got %q", etag)
	}

	rrList := doMDReq(t, h, http.MethodGet, "/parties/"+partyID.String()+"/roles", nil, hdrs)
	if rrList.Code != http.StatusOK {
		t.Fatalf("expected 200 on list roles, got %d body=%s", rrList.Code, rrList.Body.String())
	}
	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rrList.Body.Bytes(), &envelope); err != nil || len(envelope.Data) != 1 || envelope.Data[0]["roleCode"] != "CUSTOMER" {
		t.Fatalf("unexpected roles list: %s err=%v", rrList.Body.String(), err)
	}

	if rr := doMDReq(t, h, http.MethodDelete, "/parties/"+partyID.String()+"/roles/"+roleID.String(), nil, hdrs); rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("expected 428 without If-Match, got %d", rr.Code)
	}
	otherParty := uuid.New()
	if rr := doMDReq(t, h, http.MethodDelete, "/parties/"+otherParty.String()+"/roles/"+roleID.String(), nil, map[string]string{
		"X-Org-Scope":   hdrs["X-Org-Scope"],
		"X-User-ID":     hdrs["X-User-ID"],
		"X-Permissions": hdrs["X-Permissions"],
		"If-Match":      `"1"`,
	}); rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 deleting role under wrong party, got %d", rr.Code)
	}
	delHdrs := map[string]string{
		"X-Org-Scope":   hdrs["X-Org-Scope"],
		"X-User-ID":     hdrs["X-User-ID"],
		"X-Permissions": hdrs["X-Permissions"],
		"If-Match":      `"1"`,
	}
	if rr := doMDReq(t, h, http.MethodDelete, "/parties/"+partyID.String()+"/roles/"+roleID.String(), nil, delHdrs); rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting role, got %d body=%s", rr.Code, rr.Body.String())
	}
	if len(store.roleEvents) != 2 || store.roleEvents[1].AggregateType != "PartyRole" {
		t.Fatalf("expected delete role outbox event, got %+v", store.roleEvents)
	}

	store.missingPartyID = otherParty
	if rr := doMDReq(t, h, http.MethodGet, "/parties/"+otherParty.String()+"/roles", nil, hdrs); rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing party roles, got %d", rr.Code)
	}
	if rr := doMDReq(t, h, http.MethodPost, "/parties/"+otherParty.String()+"/roles", map[string]any{"roleCode": "VENDOR"}, hdrs); rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 assigning role to missing party, got %d", rr.Code)
	}
}

func TestPartnerFunctionLifecycle(t *testing.T) {
	store := &fakeMDStore{}
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)
	partyID := uuid.MustParse("10000000-0000-0000-0000-000000000031")
	partnerID := uuid.MustParse("10000000-0000-0000-0000-000000000032")
	hdrs := mdHdrs("masterdata:read,masterdata:write")

	if rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/partner-functions", map[string]any{
		"functionCode": "SHIP_TO",
		"partnerId":    "not-a-uuid",
	}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid partnerId, got %d", rr.Code)
	}
	if rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/partner-functions", map[string]any{
		"functionCode": "WRONG",
		"partnerId":    partnerID.String(),
	}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid functionCode, got %d", rr.Code)
	}

	rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/partner-functions", map[string]any{
		"functionCode": " ship_to ",
		"partnerId":    partnerID.String(),
		"isDefault":    true,
	}, hdrs)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create partner function, got %d body=%s", rr.Code, rr.Body.String())
	}
	if store.lastFunctionIn.FunctionCode != "SHIP_TO" || store.lastFunctionIn.PartnerID != partnerID || !store.lastFunctionIn.IsDefault {
		t.Fatalf("unexpected persisted partner function: %+v", store.lastFunctionIn)
	}
	if len(store.functionEvents) != 1 || store.functionEvents[0].EventType != "masterdata.partner_function.upserted" || store.functionEvents[0].AggregateType != "PartnerFunction" {
		t.Fatalf("unexpected partner function outbox events: %+v", store.functionEvents)
	}
	functionID, err := uuid.Parse(decodeBodyMap(t, rr.Body.Bytes())["id"].(string))
	if err != nil {
		t.Fatalf("parse partner function id: %v", err)
	}

	if rr := doMDReq(t, h, http.MethodGet, "/parties/"+partyID.String()+"/partner-functions?functionCode=BOGUS", nil, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid functionCode filter, got %d", rr.Code)
	}
	rrList := doMDReq(t, h, http.MethodGet, "/parties/"+partyID.String()+"/partner-functions?functionCode=SHIP_TO", nil, hdrs)
	if rrList.Code != http.StatusOK {
		t.Fatalf("expected 200 on list partner functions, got %d body=%s", rrList.Code, rrList.Body.String())
	}
	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rrList.Body.Bytes(), &envelope); err != nil || len(envelope.Data) != 1 || envelope.Data[0]["partnerId"] != partnerID.String() || envelope.Data[0]["isDefault"] != true {
		t.Fatalf("unexpected partner functions list: %s err=%v", rrList.Body.String(), err)
	}

	delHdrs := map[string]string{
		"X-Org-Scope":   hdrs["X-Org-Scope"],
		"X-User-ID":     hdrs["X-User-ID"],
		"X-Permissions": hdrs["X-Permissions"],
		"If-Match":      `"1"`,
	}
	if rr := doMDReq(t, h, http.MethodDelete, "/parties/"+partyID.String()+"/partner-functions/"+functionID.String(), nil, delHdrs); rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting partner function, got %d body=%s", rr.Code, rr.Body.String())
	}
	if len(store.functionEvents) != 2 || store.functionEvents[1].AggregateType != "PartnerFunction" {
		t.Fatalf("expected delete partner function outbox event, got %+v", store.functionEvents)
	}

	store.missingPartyID = partnerID
	if rr := doMDReq(t, h, http.MethodPost, "/parties/"+partyID.String()+"/partner-functions", map[string]any{
		"functionCode": "BILL_TO",
		"partnerId":    partnerID.String(),
	}, hdrs); rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when partner party is missing, got %d", rr.Code)
	}
}
