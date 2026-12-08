package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestPhysicalInventorySnapshotCountAndPostAdjustment(t *testing.T) {
	store := newFakeInvStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	itemID := uuid.NewString()
	rw := "inventory:read,inventory:write"

	// Create warehouse + initial stock 10
	rec := doInvReq(t, handler, http.MethodPost, "/warehouses", orgID, userID, rw, nil, map[string]any{"code": "WH-OP", "name": "Warehouse Opname"})
	var wh warehouseDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &wh)
	doInvReq(t, handler, http.MethodPost, "/stock-movements", orgID, userID, rw, map[string]string{"Idempotency-Key": "init-1"}, map[string]any{
		"warehouseId": wh.ID, "itemId": itemID, "movementType": "Receipt", "quantity": "10", "unitCost": "100",
	})

	// Create physical count snapshot
	recCnt := doInvReq(t, handler, http.MethodPost, "/physical-counts", orgID, userID, rw, map[string]string{"Idempotency-Key": "pi-1"}, map[string]any{
		"countNo": "PI-2026-001", "warehouseId": wh.ID, "countDate": "2026-12-08",
	})
	if recCnt.Code != http.StatusCreated {
		t.Fatalf("create count expected 201, got %d (%s)", recCnt.Code, recCnt.Body.String())
	}
	var cnt physicalCountDTO
	_ = json.Unmarshal(recCnt.Body.Bytes(), &cnt)
	if len(cnt.Lines) != 1 || cnt.Lines[0].SystemQty != "10.0000" {
		t.Fatalf("expected snapshot systemQty=10.0000, got %+v", cnt.Lines)
	}

	// Update counted quantity to 8 -> variance -2.0000
	recUpd := doInvReq(t, handler, http.MethodPut, "/physical-counts/"+cnt.ID+"/lines", orgID, userID, rw, nil, map[string]any{
		"lines": []map[string]any{{"itemId": itemID, "countedQty": "8"}},
	})
	if recUpd.Code != http.StatusOK {
		t.Fatalf("update lines expected 200, got %d (%s)", recUpd.Code, recUpd.Body.String())
	}
	_ = json.Unmarshal(recUpd.Body.Bytes(), &cnt)
	if cnt.Status != "Counted" || cnt.Lines[0].VarianceQty != "-2.0000" {
		t.Fatalf("expected Counted & variance -2.0000, got %+v", cnt)
	}

	// Post adjustment -> status Posted & outbox emitted
	recPost := doInvReq(t, handler, http.MethodPost, "/physical-counts/"+cnt.ID+"/post", orgID, userID, rw, nil, nil)
	if recPost.Code != http.StatusOK {
		t.Fatalf("post count expected 200, got %d (%s)", recPost.Code, recPost.Body.String())
	}
	_ = json.Unmarshal(recPost.Body.Bytes(), &cnt)
	if cnt.Status != "Posted" {
		t.Fatalf("expected Posted, got %s", cnt.Status)
	}
	if len(store.outbox) == 0 || store.outbox[len(store.outbox)-1].EventType != "inventory.stock_opname.posted" {
		t.Fatalf("expected inventory.stock_opname.posted outbox event, got %+v", store.outbox)
	}
}
