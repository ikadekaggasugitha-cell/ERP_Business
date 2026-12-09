package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestEWMBinBatchFEFOAndQMUsageDecision(t *testing.T) {
	store := newFakeInvStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	itemID := uuid.NewString()
	rw := "inventory:read,inventory:write"

	// Create warehouse + storage bin
	recWh := doInvReq(t, handler, http.MethodPost, "/warehouses", orgID, userID, rw, nil, map[string]any{"code": "WH-EWM", "name": "EWM Hub"})
	var wh warehouseDTO
	_ = json.Unmarshal(recWh.Body.Bytes(), &wh)

	recBin := doInvReq(t, handler, http.MethodPost, "/storage-bins", orgID, userID, rw, map[string]string{"Idempotency-Key": "bin-1"}, map[string]any{
		"warehouseId": wh.ID, "code": "PICK-A1-01", "zone": "Pick", "maxCapacity": "500",
	})
	if recBin.Code != http.StatusCreated {
		t.Fatalf("create bin expected 201, got %d (%s)", recBin.Code, recBin.Body.String())
	}
	var bin storageBinDTO
	_ = json.Unmarshal(recBin.Body.Bytes(), &bin)

	// Create 2 batches + FEFO pick plan (8 units across 6 + 10)
	for i, batch := range []map[string]any{
		{"warehouseId": wh.ID, "storageBinId": bin.ID, "itemId": itemID, "batchNo": "BATCH-EARLY", "expiryDate": "2027-01-15", "onHandQty": "6"},
		{"warehouseId": wh.ID, "storageBinId": bin.ID, "itemId": itemID, "batchNo": "BATCH-LATE", "expiryDate": "2027-06-30", "onHandQty": "10"},
	} {
		recB := doInvReq(t, handler, http.MethodPost, "/stock-batches", orgID, userID, rw, map[string]string{"Idempotency-Key": "bat-" + string(rune('1'+i))}, batch)
		if recB.Code != http.StatusCreated {
			t.Fatalf("create batch expected 201, got %d (%s)", recB.Code, recB.Body.String())
		}
	}

	recPick := doInvReq(t, handler, http.MethodPost, "/stock-batches/pick-plan", orgID, userID, rw, nil, map[string]any{
		"warehouseId": wh.ID, "itemId": itemID, "requiredQty": "8", "strategy": "FEFO",
	})
	if recPick.Code != http.StatusOK {
		t.Fatalf("pick plan expected 200, got %d (%s)", recPick.Code, recPick.Body.String())
	}
	var pick struct {
		AllocatedQty string           `json:"allocatedQty"`
		ShortageQty  string           `json:"shortageQty"`
		Lines        []map[string]any `json:"lines"`
	}
	_ = json.Unmarshal(recPick.Body.Bytes(), &pick)
	if pick.AllocatedQty != "8.0000" || pick.ShortageQty != "0.0000" || len(pick.Lines) != 2 || pick.Lines[0]["pickQty"] != "6.0000" {
		t.Fatalf("unexpected FEFO pick plan: %+v", pick)
	}

	// Create Inspection Plan + Lot + Record Usage Decision
	recPlan := doInvReq(t, handler, http.MethodPost, "/inspection-plans", orgID, userID, rw, map[string]string{"Idempotency-Key": "qp-1"}, map[string]any{
		"code": "QIP-01", "itemId": itemID, "inspectionStage": "Inbound", "checkCriteria": "Moisture < 12%", "sampleSizePct": "10",
	})
	if recPlan.Code != http.StatusCreated {
		t.Fatalf("create plan expected 201, got %d (%s)", recPlan.Code, recPlan.Body.String())
	}
	var plan inspectionPlanDTO
	_ = json.Unmarshal(recPlan.Body.Bytes(), &plan)

	recLot := doInvReq(t, handler, http.MethodPost, "/inspection-lots", orgID, userID, rw, map[string]string{"Idempotency-Key": "ql-1"}, map[string]any{
		"lotNo": "QMLOT-001", "inspectionPlanId": plan.ID, "warehouseId": wh.ID, "itemId": itemID, "inspectedQty": "10",
	})
	if recLot.Code != http.StatusCreated {
		t.Fatalf("create lot expected 201, got %d (%s)", recLot.Code, recLot.Body.String())
	}
	var lot inspectionLotDTO
	_ = json.Unmarshal(recLot.Body.Bytes(), &lot)

	// Invalid sum (8 + 1 != 10) -> 422
	recBad := doInvReq(t, handler, http.MethodPost, "/inspection-lots/"+lot.ID+"/usage-decision", orgID, userID, rw, nil, map[string]any{
		"usageDecision": "ReleaseUnrestricted", "passedQty": "8", "rejectedQty": "1",
	})
	if recBad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 QTY_MISMATCH, got %d", recBad.Code)
	}

	// Valid decision (9 + 1 = 10) -> Partial + outbox event
	recOk := doInvReq(t, handler, http.MethodPost, "/inspection-lots/"+lot.ID+"/usage-decision", orgID, userID, rw, nil, map[string]any{
		"usageDecision": "ReleaseUnrestricted", "passedQty": "9", "rejectedQty": "1", "capaNotes": "1 unit dented packaging",
	})
	if recOk.Code != http.StatusOK {
		t.Fatalf("usage decision expected 200, got %d (%s)", recOk.Code, recOk.Body.String())
	}
	if len(store.outbox) == 0 || store.outbox[len(store.outbox)-1].EventType != "inventory.qm.decision_recorded" {
		t.Fatalf("expected inventory.qm.decision_recorded outbox, got %+v", store.outbox)
	}
}
