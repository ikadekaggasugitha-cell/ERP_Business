package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestWorkCentersAndRoutingLifecycle(t *testing.T) {
	store := newFakeMfgStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	bomID := uuid.NewString()
	rw := "manufacturing:read,manufacturing:write"

	// Create Work Center
	recWC := doMfgReq(t, handler, http.MethodPost, "/work-centers", orgID, userID, rw, map[string]string{"Idempotency-Key": "wc-1"}, map[string]any{
		"code": "WC-CNC-01", "name": "CNC Machining Cell 1", "capacityHoursPerDay": "16.00", "hourlyRate": "250000",
	})
	if recWC.Code != http.StatusCreated {
		t.Fatalf("create WC expected 201, got %d (%s)", recWC.Code, recWC.Body.String())
	}
	var wc workCenterDTO
	_ = json.Unmarshal(recWC.Body.Bytes(), &wc)

	// Add Routing Step for BOM
	recStep := doMfgReq(t, handler, http.MethodPost, "/routings", orgID, userID, rw, map[string]string{"Idempotency-Key": "rt-1"}, map[string]any{
		"bomId": bomID, "stepNo": 10, "workCenterId": wc.ID, "operationName": "Rough Milling", "setupMinutes": "15", "runMinutesPerUnit": "4.5",
	})
	if recStep.Code != http.StatusCreated {
		t.Fatalf("create routing step expected 201, got %d (%s)", recStep.Code, recStep.Body.String())
	}
	var step routingStepDTO
	_ = json.Unmarshal(recStep.Body.Bytes(), &step)

	// Filter routings by bomId
	recList := doMfgReq(t, handler, http.MethodGet, "/routings?bomId="+bomID, orgID, userID, rw, nil, nil)
	if recList.Code != http.StatusOK {
		t.Fatalf("list routings expected 200, got %d", recList.Code)
	}
	if len(store.routings) != 1 || len(store.workCenters) != 1 {
		t.Fatalf("expected 1 wc & 1 routing step, got wc=%d rt=%d", len(store.workCenters), len(store.routings))
	}

	// Delete routing step and work center
	if recDel := doMfgReq(t, handler, http.MethodDelete, "/routings/"+step.ID, orgID, userID, rw, nil, nil); recDel.Code != http.StatusNoContent {
		t.Fatalf("delete routing expected 204, got %d", recDel.Code)
	}
	if recDel := doMfgReq(t, handler, http.MethodDelete, "/work-centers/"+wc.ID, orgID, userID, rw, nil, nil); recDel.Code != http.StatusNoContent {
		t.Fatalf("delete wc expected 204, got %d", recDel.Code)
	}
}
