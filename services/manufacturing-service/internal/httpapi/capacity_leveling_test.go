package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestWorkCenterCapacityLoad(t *testing.T) {
	store := newFakeMfgStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	prodID := uuid.NewString()
	rw := "manufacturing:read,manufacturing:write"

	// Create BOM + Work Center (8h/day) + Routing (60 min setup + 30 min/unit) + WO (qty 20 => 660 min = 11h > 8h on 1 day horizon)
	recBom := doMfgReq(t, handler, http.MethodPost, "/bill-of-materials", orgID, userID, rw, map[string]string{"Idempotency-Key": "bom-cap"}, map[string]any{
		"code": "BOM-CAP", "productItemId": prodID, "version": 1,
		"lines": []map[string]any{{"lineNo": 1, "componentItemId": uuid.NewString(), "quantity": "1", "uom": "PCS"}},
	})
	if recBom.Code != http.StatusCreated {
		t.Fatalf("create BOM failed: %d %s", recBom.Code, recBom.Body.String())
	}
	var bom struct{ ID string `json:"id"` }
	_ = json.Unmarshal(recBom.Body.Bytes(), &bom)

	recWC := doMfgReq(t, handler, http.MethodPost, "/work-centers", orgID, userID, rw, map[string]string{"Idempotency-Key": "wc-cap"}, map[string]any{
		"code": "WC-PRESS-01", "name": "Hydraulic Press", "capacityHoursPerDay": "8", "hourlyRate": "100000",
	})
	if recWC.Code != http.StatusCreated {
		t.Fatalf("create WC failed: %d %s", recWC.Code, recWC.Body.String())
	}
	var wc workCenterDTO
	_ = json.Unmarshal(recWC.Body.Bytes(), &wc)

	recRT := doMfgReq(t, handler, http.MethodPost, "/routings", orgID, userID, rw, map[string]string{"Idempotency-Key": "rt-cap"}, map[string]any{
		"bomId": bom.ID, "stepNo": 10, "workCenterId": wc.ID, "operationName": "Press", "setupMinutes": "60", "runMinutesPerUnit": "30",
	})
	if recRT.Code != http.StatusCreated {
		t.Fatalf("create routing failed: %d %s", recRT.Code, recRT.Body.String())
	}

	recWO := doMfgReq(t, handler, http.MethodPost, "/work-orders", orgID, userID, rw, map[string]string{"Idempotency-Key": "wo-cap"}, map[string]any{
		"woNo": "WO-CAP-1", "productItemId": prodID, "bomId": bom.ID, "plannedQty": "20",
	})
	if recWO.Code != http.StatusCreated {
		t.Fatalf("create WO failed: %d %s", recWO.Code, recWO.Body.String())
	}

	recLoad := doMfgReq(t, handler, http.MethodGet, "/work-centers/capacity-load?horizonDays=1", orgID, userID, rw, nil, nil)
	if recLoad.Code != http.StatusOK {
		t.Fatalf("capacity-load expected 200, got %d (%s)", recLoad.Code, recLoad.Body.String())
	}
	var body struct {
		HorizonDays     int              `json:"horizonDays"`
		OverloadedCount int              `json:"overloadedCount"`
		Data            []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(recLoad.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.OverloadedCount != 1 || len(body.Data) != 1 {
		t.Fatalf("expected 1 overloaded WC, got %+v", body)
	}
	if body.Data[0]["requiredHours"] != "11.00" || body.Data[0]["availableHours"] != "8.00" {
		t.Fatalf("unexpected load metrics: %+v", body.Data[0])
	}
}
