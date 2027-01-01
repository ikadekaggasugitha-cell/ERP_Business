package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type fakeMDStore struct {
	updatedEvents    []masterdatadb.InsertOutboxParams
	allEvents        []masterdatadb.InsertOutboxParams
	lastPartyIn      masterdatadb.CreatePartyParams
	lastItemIn       masterdatadb.CreateItemParams
	roles            map[uuid.UUID]masterdatadb.GetPartyRoleRow
	partnerFunctions map[uuid.UUID]masterdatadb.GetPartnerFunctionRow
	lastRoleIn       masterdatadb.CreatePartyRoleParams
	lastFunctionIn   masterdatadb.CreatePartnerFunctionParams
	roleEvents       []masterdatadb.InsertOutboxParams
	functionEvents   []masterdatadb.InsertOutboxParams
	missingPartyID   uuid.UUID
	itemViews        map[uuid.UUID]masterdatadb.GetItemViewRow
	variantChars     map[uuid.UUID]masterdatadb.GetItemVariantCharacteristicRow
	itemViewEvents   []masterdatadb.InsertOutboxParams
}

func (f *fakeMDStore) CreatePartyAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreatePartyParams, _ []masterdatadb.CreatePartyAddressParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartyRow, error) {
	f.lastPartyIn = arg
	f.allEvents = append(f.allEvents, ev)
	return masterdatadb.CreatePartyRow{ID: uuid.MustParse("10000000-0000-0000-0000-000000000031"), RowVersion: 1}, nil
}

func (f *fakeMDStore) GetPartyWithAddresses(_ context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.MdParty, []masterdatadb.ListPartyAddressesRow, error) {
	return masterdatadb.MdParty{ID: id, OrganizationID: scope[0], Code: "CUST-1", Name: "PT Acme", PartyType: "customer", RowVersion: 1}, nil, nil
}

func (f *fakeMDStore) ListPartiesWithCount(_ context.Context, scope []uuid.UUID, _ masterdatadb.ListPartiesParams) ([]masterdatadb.ListPartiesRow, int64, error) {
	return []masterdatadb.ListPartiesRow{{ID: uuid.New(), OrganizationID: scope[0], Code: "CUST-1", Name: "PT Acme", PartyType: "customer", RowVersion: 1}}, 1, nil
}

func (f *fakeMDStore) UpdatePartyAndEmit(_ context.Context, _ []uuid.UUID, _ masterdatadb.UpdatePartyParams, events ...masterdatadb.InsertOutboxParams) (int32, error) {
	f.updatedEvents = append(f.updatedEvents, events...)
	f.allEvents = append(f.allEvents, events...)
	return 2, nil
}

func (f *fakeMDStore) DeletePartyAndEmit(_ context.Context, _ []uuid.UUID, _ masterdatadb.DeletePartyParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	f.allEvents = append(f.allEvents, ev)
	return 1, nil
}

func (f *fakeMDStore) CreatePartyRoleAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreatePartyRoleParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartyRoleRow, error) {
	if arg.PartyID == f.missingPartyID {
		return masterdatadb.CreatePartyRoleRow{}, repository.ErrPartyNotFound
	}
	f.lastRoleIn = arg
	f.roleEvents = append(f.roleEvents, ev)
	if f.roles == nil {
		f.roles = make(map[uuid.UUID]masterdatadb.GetPartyRoleRow)
	}
	id := uuid.New()
	f.roles[id] = masterdatadb.GetPartyRoleRow{ID: id, OrganizationID: arg.OrganizationID, PartyID: arg.PartyID, RoleCode: arg.RoleCode, RowVersion: 1}
	return masterdatadb.CreatePartyRoleRow{ID: id, RowVersion: 1}, nil
}

func (f *fakeMDStore) ListPartyRoles(_ context.Context, _ []uuid.UUID, partyID uuid.UUID) ([]masterdatadb.ListPartyRolesRow, error) {
	if partyID == f.missingPartyID {
		return nil, repository.ErrPartyNotFound
	}
	out := make([]masterdatadb.ListPartyRolesRow, 0)
	for _, r := range f.roles {
		if r.PartyID != partyID {
			continue
		}
		out = append(out, masterdatadb.ListPartyRolesRow{ID: r.ID, OrganizationID: r.OrganizationID, PartyID: r.PartyID, RoleCode: r.RoleCode, RowVersion: r.RowVersion})
	}
	return out, nil
}

func (f *fakeMDStore) GetPartyRole(_ context.Context, _ []uuid.UUID, id uuid.UUID) (masterdatadb.GetPartyRoleRow, error) {
	row, ok := f.roles[id]
	if !ok {
		return masterdatadb.GetPartyRoleRow{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeMDStore) DeletePartyRoleAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.DeletePartyRoleParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	row, ok := f.roles[arg.ID]
	if !ok || row.PartyID != arg.PartyID || row.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.roles, arg.ID)
	f.roleEvents = append(f.roleEvents, ev)
	return 1, nil
}

func (f *fakeMDStore) CreatePartnerFunctionAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreatePartnerFunctionParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartnerFunctionRow, error) {
	if arg.PartyID == f.missingPartyID || arg.PartnerID == f.missingPartyID {
		return masterdatadb.CreatePartnerFunctionRow{}, repository.ErrPartyNotFound
	}
	f.lastFunctionIn = arg
	f.functionEvents = append(f.functionEvents, ev)
	if f.partnerFunctions == nil {
		f.partnerFunctions = make(map[uuid.UUID]masterdatadb.GetPartnerFunctionRow)
	}
	id := uuid.New()
	f.partnerFunctions[id] = masterdatadb.GetPartnerFunctionRow{
		ID: id, OrganizationID: arg.OrganizationID, PartyID: arg.PartyID,
		FunctionCode: arg.FunctionCode, PartnerID: arg.PartnerID, IsDefault: arg.IsDefault, RowVersion: 1,
	}
	return masterdatadb.CreatePartnerFunctionRow{ID: id, RowVersion: 1}, nil
}

func (f *fakeMDStore) ListPartnerFunctions(_ context.Context, _ []uuid.UUID, arg masterdatadb.ListPartnerFunctionsParams) ([]masterdatadb.ListPartnerFunctionsRow, error) {
	if arg.PartyID == f.missingPartyID {
		return nil, repository.ErrPartyNotFound
	}
	out := make([]masterdatadb.ListPartnerFunctionsRow, 0)
	for _, r := range f.partnerFunctions {
		if r.PartyID != arg.PartyID || (arg.FunctionCode != nil && r.FunctionCode != *arg.FunctionCode) {
			continue
		}
		out = append(out, masterdatadb.ListPartnerFunctionsRow{
			ID: r.ID, OrganizationID: r.OrganizationID, PartyID: r.PartyID,
			FunctionCode: r.FunctionCode, PartnerID: r.PartnerID, PartnerCode: "BP-PARTNER",
			PartnerName: "Partner", PartnerPartyType: "customer", IsDefault: r.IsDefault, RowVersion: r.RowVersion,
		})
	}
	return out, nil
}

func (f *fakeMDStore) GetPartnerFunction(_ context.Context, _ []uuid.UUID, id uuid.UUID) (masterdatadb.GetPartnerFunctionRow, error) {
	row, ok := f.partnerFunctions[id]
	if !ok {
		return masterdatadb.GetPartnerFunctionRow{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeMDStore) DeletePartnerFunctionAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.DeletePartnerFunctionParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	row, ok := f.partnerFunctions[arg.ID]
	if !ok || row.PartyID != arg.PartyID || row.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.partnerFunctions, arg.ID)
	f.functionEvents = append(f.functionEvents, ev)
	return 1, nil
}

func (f *fakeMDStore) CreateItemAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreateItemParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemRow, error) {
	f.lastItemIn = arg
	f.allEvents = append(f.allEvents, ev)
	return masterdatadb.CreateItemRow{ID: uuid.MustParse("10000000-0000-0000-0000-000000000032"), RowVersion: 1}, nil
}

func (f *fakeMDStore) GetItemWithUOMs(_ context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.MdItem, []masterdatadb.ListItemUOMsRow, error) {
	one, _ := platform.ParseNumeric("1")
	box, _ := platform.ParseNumeric("12")
	return masterdatadb.MdItem{ID: id, OrganizationID: scope[0], Code: "SKU-1", Name: "Unit", ItemType: "stock", BaseUom: "PCS", RowVersion: 1},
		[]masterdatadb.ListItemUOMsRow{
			{ID: uuid.New(), ItemID: id, UomCode: "PCS", ConversionToBase: one, IsBase: true, RowVersion: 1},
			{ID: uuid.New(), ItemID: id, UomCode: "BOX", ConversionToBase: box, IsBase: false, RowVersion: 1},
		}, nil
}

func (f *fakeMDStore) ListItemsWithCount(_ context.Context, scope []uuid.UUID, _ masterdatadb.ListItemsParams) ([]masterdatadb.ListItemsRow, int64, error) {
	return []masterdatadb.ListItemsRow{{ID: uuid.New(), OrganizationID: scope[0], Code: "SKU-1", Name: "Unit", ItemType: "stock", BaseUom: "PCS", RowVersion: 1}}, 1, nil
}

func (f *fakeMDStore) UpdateItemAndEmit(_ context.Context, _ []uuid.UUID, _ masterdatadb.UpdateItemParams, ev masterdatadb.InsertOutboxParams) (int32, error) {
	f.allEvents = append(f.allEvents, ev)
	return 2, nil
}

func (f *fakeMDStore) DeleteItemAndEmit(_ context.Context, _ []uuid.UUID, _ masterdatadb.DeleteItemParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	f.allEvents = append(f.allEvents, ev)
	return 1, nil
}

func mdHdrs(perms string) map[string]string {
	return map[string]string{
		"X-Org-Scope":   "00000000-0000-0000-0000-000000000001",
		"X-User-ID":     "00000000-0000-0000-0000-000000000010",
		"X-Permissions": perms,
	}
}

func doMDReq(t *testing.T, h http.Handler, method, path string, body any, hdrs map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	for k, v := range hdrs {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestMasterdataPartiesAndItemsCRUD(t *testing.T) {
	store := &fakeMDStore{}
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)

	if rr := doMDReq(t, h, http.MethodGet, "/items", nil, mdHdrs("user:read")); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without masterdata:read, got %d", rr.Code)
	}

	hdrs := mdHdrs("masterdata:read,masterdata:write")
	if rr := doMDReq(t, h, http.MethodPost, "/parties", map[string]any{
		"code":      "BAD",
		"name":      "Bad",
		"partyType": "alien",
	}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid partyType, got %d", rr.Code)
	}

	hdrs["If-Match"] = `"1"`
	rr := doMDReq(t, h, http.MethodPut, "/parties/10000000-0000-0000-0000-000000000031", map[string]any{
		"name":      "PT Acme Updated",
		"partyType": "both",
	}, hdrs)
	if rr.Code != http.StatusOK || len(store.updatedEvents) != 1 {
		t.Fatalf("expected 200 and 1 outbox event (party.upserted) on party update, got %d (%d events)", rr.Code, len(store.updatedEvents))
	}

	if rr := doMDReq(t, h, http.MethodPost, "/items", map[string]any{
		"code":     "SKU-1",
		"name":     "Item 1",
		"itemType": "stock",
		"baseUom":  "pcs",
	}, hdrs); rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create item, got %d", rr.Code)
	}

	if rr := doMDReq(t, h, http.MethodGet, "/items", nil, hdrs); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on list items, got %d", rr.Code)
	}

	rrParty := doMDReq(t, h, http.MethodPost, "/parties", map[string]any{
		"code":             "CUST-CR",
		"name":             "PT Kredit Utama",
		"partyType":        "customer",
		"creditLimit":      "250000000.0000",
		"paymentTermsDays": 45,
		"currencyCode":     "IDR",
		"isCreditBlocked":  false,
	}, hdrs)
	if rrParty.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create party with credit fields, got %d body=%s", rrParty.Code, rrParty.Body.String())
	}
	if store.lastPartyIn.PaymentTermsDays != 45 || platform.FormatNumeric(store.lastPartyIn.CreditLimit, 4) != "250000000.0000" {
		t.Fatalf("unexpected persisted party credit fields: %+v", store.lastPartyIn)
	}

	rrItem := doMDReq(t, h, http.MethodPost, "/items", map[string]any{
		"code":              "SKU-MV",
		"name":              "Multi View Material",
		"itemType":          "stock",
		"baseUom":           "PCS",
		"leadTimeDays":      7,
		"reorderPoint":      "20.0000",
		"safetyStock":       "10.0000",
		"valuationMethod":   "FIFO",
		"standardCost":      "125000.0000",
		"defaultSalesPrice": "175000.0000",
	}, hdrs)
	if rrItem.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create item with multi-view fields, got %d body=%s", rrItem.Code, rrItem.Body.String())
	}
	if store.lastItemIn.ValuationMethod != "FIFO" || store.lastItemIn.LeadTimeDays != 7 || platform.FormatNumeric(store.lastItemIn.DefaultSalesPrice, 4) != "175000.0000" {
		t.Fatalf("unexpected persisted item multi-view fields: %+v", store.lastItemIn)
	}
}
