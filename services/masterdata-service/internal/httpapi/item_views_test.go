package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (f *fakeMDStore) CreateItemViewAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreateItemViewParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemViewRow, error) {
	id := uuid.New()
	if f.itemViews == nil {
		f.itemViews = make(map[uuid.UUID]masterdatadb.GetItemViewRow)
	}
	f.itemViews[id] = masterdatadb.GetItemViewRow{
		ID: id, OrganizationID: arg.OrganizationID, ItemID: arg.ItemID, ViewScope: arg.ViewScope,
		PlantID: arg.PlantID, SalesOrgID: arg.SalesOrgID, WarehouseID: arg.WarehouseID,
		MrpType: arg.MrpType, ProcurementType: arg.ProcurementType, LeadTimeDays: arg.LeadTimeDays,
		SafetyStock: arg.SafetyStock, StorageGroup: arg.StorageGroup, PriceGroup: arg.PriceGroup,
		IsActive: arg.IsActive, RowVersion: 1,
	}
	f.itemViewEvents = append(f.itemViewEvents, ev)
	return masterdatadb.CreateItemViewRow{ID: id, RowVersion: 1}, nil
}

func (f *fakeMDStore) ListItemViews(_ context.Context, _ []uuid.UUID, itemID uuid.UUID, viewScope *string) ([]masterdatadb.ListItemViewsRow, error) {
	out := make([]masterdatadb.ListItemViewsRow, 0)
	for _, v := range f.itemViews {
		if v.ItemID != itemID || (viewScope != nil && v.ViewScope != *viewScope) {
			continue
		}
		out = append(out, masterdatadb.ListItemViewsRow{
			ID: v.ID, OrganizationID: v.OrganizationID, ItemID: v.ItemID, ViewScope: v.ViewScope,
			PlantID: v.PlantID, SalesOrgID: v.SalesOrgID, WarehouseID: v.WarehouseID,
			MrpType: v.MrpType, ProcurementType: v.ProcurementType, LeadTimeDays: v.LeadTimeDays,
			SafetyStock: v.SafetyStock, StorageGroup: v.StorageGroup, PriceGroup: v.PriceGroup,
			IsActive: v.IsActive, RowVersion: v.RowVersion,
		})
	}
	return out, nil
}

func (f *fakeMDStore) GetItemView(_ context.Context, _ []uuid.UUID, id uuid.UUID) (masterdatadb.GetItemViewRow, error) {
	v, ok := f.itemViews[id]
	if !ok {
		return masterdatadb.GetItemViewRow{}, pgx.ErrNoRows
	}
	return v, nil
}

func (f *fakeMDStore) DeleteItemViewAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.DeleteItemViewParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	v, ok := f.itemViews[arg.ID]
	if !ok || v.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.itemViews, arg.ID)
	f.itemViewEvents = append(f.itemViewEvents, ev)
	return 1, nil
}

func (f *fakeMDStore) CreateVariantCharacteristicAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreateItemVariantCharacteristicParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemVariantCharacteristicRow, error) {
	id := uuid.New()
	if f.variantChars == nil {
		f.variantChars = make(map[uuid.UUID]masterdatadb.GetItemVariantCharacteristicRow)
	}
	f.variantChars[id] = masterdatadb.GetItemVariantCharacteristicRow{
		ID: id, OrganizationID: arg.OrganizationID, ItemID: arg.ItemID,
		CharacteristicName: arg.CharacteristicName, CharacteristicValue: arg.CharacteristicValue,
		IsActive: arg.IsActive, RowVersion: 1,
	}
	f.itemViewEvents = append(f.itemViewEvents, ev)
	return masterdatadb.CreateItemVariantCharacteristicRow{ID: id, RowVersion: 1}, nil
}

func (f *fakeMDStore) ListVariantCharacteristics(_ context.Context, _ []uuid.UUID, itemID uuid.UUID) ([]masterdatadb.ListItemVariantCharacteristicsRow, error) {
	out := make([]masterdatadb.ListItemVariantCharacteristicsRow, 0)
	for _, c := range f.variantChars {
		if c.ItemID != itemID {
			continue
		}
		out = append(out, masterdatadb.ListItemVariantCharacteristicsRow{
			ID: c.ID, OrganizationID: c.OrganizationID, ItemID: c.ItemID,
			CharacteristicName: c.CharacteristicName, CharacteristicValue: c.CharacteristicValue,
			IsActive: c.IsActive, RowVersion: c.RowVersion,
		})
	}
	return out, nil
}

func (f *fakeMDStore) GetVariantCharacteristic(_ context.Context, _ []uuid.UUID, id uuid.UUID) (masterdatadb.GetItemVariantCharacteristicRow, error) {
	c, ok := f.variantChars[id]
	if !ok {
		return masterdatadb.GetItemVariantCharacteristicRow{}, pgx.ErrNoRows
	}
	return c, nil
}

func (f *fakeMDStore) DeleteVariantCharacteristicAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.DeleteItemVariantCharacteristicParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	c, ok := f.variantChars[arg.ID]
	if !ok || c.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.variantChars, arg.ID)
	f.itemViewEvents = append(f.itemViewEvents, ev)
	return 1, nil
}

func (f *fakeMDStore) CreateItemUOMAndEmit(_ context.Context, _ []uuid.UUID, arg masterdatadb.CreateItemUOMRowParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemUOMRowRow, error) {
	f.itemViewEvents = append(f.itemViewEvents, ev)
	return masterdatadb.CreateItemUOMRowRow{ID: uuid.New(), RowVersion: 1}, nil
}

func TestItemMultiViewUOMAndVariantLifecycle(t *testing.T) {
	store := &fakeMDStore{}
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)
	itemID := uuid.NewString()
	hdrs := mdHdrs("masterdata:read,masterdata:write")

	// Validation: Plant view requires plantId and no salesOrgId
	if rr := doMDReq(t, h, http.MethodPost, "/items/"+itemID+"/views", map[string]any{
		"viewScope": "Plant", "salesOrgId": uuid.NewString(),
	}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid Plant view, got %d body=%s", rr.Code, rr.Body.String())
	}

	rrView := doMDReq(t, h, http.MethodPost, "/items/"+itemID+"/views", map[string]any{
		"viewScope": "Plant", "plantId": uuid.NewString(), "mrpType": "MRP",
		"procurementType": "External", "leadTimeDays": 5, "safetyStock": "12.5",
	}, hdrs)
	if rrView.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create view, got %d body=%s", rrView.Code, rrView.Body.String())
	}
	var viewBody map[string]any
	_ = json.Unmarshal(rrView.Body.Bytes(), &viewBody)
	if viewBody["safetyStock"] != "12.5000" || viewBody["leadTimeDays"] != float64(5) {
		t.Fatalf("unexpected view body: %s", rrView.Body.String())
	}
	viewID := viewBody["id"].(string)

	rrList := doMDReq(t, h, http.MethodGet, "/items/"+itemID+"/views?viewScope=Plant", nil, hdrs)
	if rrList.Code != http.StatusOK {
		t.Fatalf("expected 200 list views, got %d", rrList.Code)
	}
	if rr := doMDReq(t, h, http.MethodGet, "/items/"+itemID+"/views?viewScope=Bogus", nil, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bogus scope filter, got %d", rr.Code)
	}

	// Delete requires If-Match and matching version
	if rr := doMDReq(t, h, http.MethodDelete, "/items/"+itemID+"/views/"+viewID, nil, hdrs); rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("expected 428 without If-Match, got %d", rr.Code)
	}
	delHdrs := map[string]string{
		"X-Org-Scope": hdrs["X-Org-Scope"], "X-User-ID": hdrs["X-User-ID"],
		"X-Permissions": hdrs["X-Permissions"], "If-Match": `"1"`,
	}
	if rr := doMDReq(t, h, http.MethodDelete, "/items/"+itemID+"/views/"+viewID, nil, delHdrs); rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete view, got %d body=%s", rr.Code, rr.Body.String())
	}

	// Variant characteristic CRUD
	rrVar := doMDReq(t, h, http.MethodPost, "/items/"+itemID+"/variant-characteristics", map[string]any{
		"characteristicName": "Color", "characteristicValue": "Blue",
	}, hdrs)
	if rrVar.Code != http.StatusCreated {
		t.Fatalf("expected 201 variant char, got %d body=%s", rrVar.Code, rrVar.Body.String())
	}
	rrVarList := doMDReq(t, h, http.MethodGet, "/items/"+itemID+"/variant-characteristics", nil, hdrs)
	if rrVarList.Code != http.StatusOK {
		t.Fatalf("expected 200 variant list, got %d", rrVarList.Code)
	}

	// UoM creation and conversion (BOX = 12 PCS, base PCS = 1)
	rrUOM := doMDReq(t, h, http.MethodPost, "/items/"+itemID+"/uoms", map[string]any{
		"uomCode": "box", "conversionToBase": "12", "isBase": false,
	}, hdrs)
	if rrUOM.Code != http.StatusCreated {
		t.Fatalf("expected 201 uom, got %d body=%s", rrUOM.Code, rrUOM.Body.String())
	}
	if len(store.itemViewEvents) < 3 {
		t.Fatalf("expected outbox events for view/variant/uom, got %d", len(store.itemViewEvents))
	}
	rrConv := doMDReq(t, h, http.MethodGet, "/items/"+itemID+"/uom-conversions?from=BOX&to=PCS&qty=2", nil, hdrs)
	if rrConv.Code != http.StatusOK {
		t.Fatalf("expected 200 conversion, got %d body=%s", rrConv.Code, rrConv.Body.String())
	}
	var convBody map[string]any
	_ = json.Unmarshal(rrConv.Body.Bytes(), &convBody)
	if convBody["convertedQuantity"] != "24.0000" {
		t.Fatalf("expected convertedQuantity 24.0000, got %v", convBody["convertedQuantity"])
	}
	if rr := doMDReq(t, h, http.MethodGet, "/items/"+itemID+"/uom-conversions?from=BOX&to=UNKNOWN&qty=1", nil, hdrs); rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown uom, got %d", rr.Code)
	}
}
