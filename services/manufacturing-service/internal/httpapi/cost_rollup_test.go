package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestBOMStandardCostRollup(t *testing.T) {
	store := newFakeMfgStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	prodID := uuid.NewString()
	compID := uuid.NewString()
	rw := "manufacturing:read,manufacturing:write"

	// Create BOM (2 PCS of compID)
	recBom := doMfgReq(t, handler, http.MethodPost, "/bill-of-materials", orgID, userID, rw, nil, map[string]any{
		"code": "BOM-COPC", "productItemId": prodID,
		"lines": []map[string]any{{"lineNo": 1, "componentItemId": compID, "quantity": "2", "uom": "PCS"}},
	})
	var bom bomDTO
	_ = json.Unmarshal(recBom.Body.Bytes(), &bom)

	// Create Work Center (60000/hour -> 1000/min) + Routing (setup 60m on lot 10 = 6m/unit, run 3m/unit -> 9m/unit -> 15000/unit)
	recWC := doMfgReq(t, handler, http.MethodPost, "/work-centers", orgID, userID, rw, nil, map[string]any{
		"code": "WC-COPC", "name": "Assembly", "capacityHoursPerDay": "8", "hourlyRate": "60000",
	})
	var wc workCenterDTO
	_ = json.Unmarshal(recWC.Body.Bytes(), &wc)

	doMfgReq(t, handler, http.MethodPost, "/routings", orgID, userID, rw, nil, map[string]any{
		"bomId": bom.ID, "stepNo": 10, "workCenterId": wc.ID, "operationName": "Assemble",
		"setupMinutes": "60", "runMinutesPerUnit": "3",
	})

	recRollup := doMfgReq(t, handler, http.MethodPost, "/bill-of-materials/"+bom.ID+"/cost-rollup", orgID, userID, rw, nil, map[string]any{
		"lotSize":        "10",
		"componentCosts": map[string]string{compID: "25000"},
	})
	if recRollup.Code != http.StatusOK {
		t.Fatalf("cost-rollup expected 200, got %d (%s)", recRollup.Code, recRollup.Body.String())
	}
	var out map[string]any
	_ = json.Unmarshal(recRollup.Body.Bytes(), &out)
	// Material = 2*25000 = 50000; Conversion = (6+3)/60 * 60000 = 9000; Unit = 59000; Lot(10) = 590000
	if out["materialCostPerUnit"] != "50000.0000" || out["conversionCostPerUnit"] != "9000.0000" || out["totalStandardCostPerUnit"] != "59000.0000" || out["lotTotalCost"] != "590000.0000" {
		t.Fatalf("unexpected CO-PC rollup calculation: %+v", out)
	}
}
