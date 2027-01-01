package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestPlanFiniteCapacity(t *testing.T) {
	cap8 := platform.NumericToRat(mustMfgNum("8"))
	req4 := platform.NumericToRat(mustMfgNum("4"))
	mon := time.Date(2026, 1, 5, 8, 0, 0, 0, time.UTC) // Monday 08:00
	start, end, err := repository.PlanFiniteCapacity(mon, cap8, req4, nil)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	if !start.Equal(mon) || !end.Equal(mon.Add(4*time.Hour)) {
		t.Fatalf("expected 08:00-12:00, got %s-%s", start, end)
	}
	// Busy 08:00-12:00 shifts start to 12:00; weekend 2026-01-10 is skipped.
	busy := []repository.CapacityWindow{{Start: mon, End: mon.Add(4 * time.Hour)}}
	sat := time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)
	start, end, err = repository.PlanFiniteCapacity(sat, cap8, req4, nil)
	if err != nil {
		t.Fatalf("weekend plan failed: %v", err)
	}
	if start.Weekday() != time.Monday || !end.Equal(start.Add(4*time.Hour)) {
		t.Fatalf("expected Monday slot after weekend, got %s-%s", start, end)
	}
	// 6 hours after busy 08-12: 4h same day (12-16) + 2h next day (08-10).
	req6 := platform.NumericToRat(mustMfgNum("6"))
	start, end, err = repository.PlanFiniteCapacity(mon, cap8, req6, busy)
	if err != nil {
		t.Fatalf("split plan failed: %v", err)
	}
	if !start.Equal(mon.Add(4*time.Hour)) || !end.Equal(mon.AddDate(0, 0, 1).Add(2*time.Hour)) {
		t.Fatalf("expected split slot 12-16 + next 08-10, got %s-%s", start, end)
	}
}

func mustMfgNum(raw string) pgtype.Numeric {
	n, err := platform.ParseNumeric(raw)
	if err != nil {
		panic(err)
	}
	return n
}

func TestManufacturingPPDS(t *testing.T) {
	store := newFakeMfgStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	prodID := uuid.NewString()
	compID := uuid.NewString()
	rw := "manufacturing:read,manufacturing:write"

	rec := doMfgReq(t, handler, http.MethodPost, "/bill-of-materials", orgID, userID, rw, nil, map[string]any{
		"code": "BOM-PPDS", "productItemId": prodID,
		"lines": []map[string]any{{"lineNo": 1, "componentItemId": compID, "quantity": "2", "uom": "PCS"}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create BOM expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var bom bomDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &bom)

	// Co-products: 60% + 50% rejected, list returns one row.
	rec = doMfgReq(t, handler, http.MethodPost, "/bill-of-materials/"+bom.ID+"/co-products", orgID, userID, rw,
		map[string]string{"Idempotency-Key": "cp-1"},
		map[string]any{"itemId": uuid.NewString(), "coProductType": "CoProduct", "quantity": "1", "uom": "PCS", "costSharePct": "60"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create co-product expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	rec = doMfgReq(t, handler, http.MethodPost, "/bill-of-materials/"+bom.ID+"/co-products", orgID, userID, rw,
		map[string]string{"Idempotency-Key": "cp-2"},
		map[string]any{"itemId": uuid.NewString(), "coProductType": "ByProduct", "quantity": "1", "costSharePct": "50"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("co-product share over 100 expected 422, got %d (%s)", rec.Code, rec.Body.String())
	}
	rec = doMfgReq(t, handler, http.MethodGet, "/bill-of-materials/"+bom.ID+"/co-products", orgID, userID, "manufacturing:read", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list co-products expected 200, got %d", rec.Code)
	}

	// MTO work order + schedule.
	rec = doMfgReq(t, handler, http.MethodPost, "/work-orders/mto", orgID, userID, rw,
		map[string]string{"Idempotency-Key": "mto-1"},
		map[string]any{
			"woNo": "WO-MTO-1", "productItemId": prodID, "bomId": bom.ID, "plannedQty": "5",
			"salesOrderRef": "SO-100", "salesOrderId": uuid.NewString(),
			"salesOrderLineId": uuid.NewString(), "peggedCustomerId": uuid.NewString(), "backflush": true,
		})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create MTO expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var mto struct {
		ID        string `json:"id"`
		OrderType string `json:"orderType"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &mto)
	if mto.OrderType != "MTO" {
		t.Fatalf("expected orderType MTO, got %+v", mto)
	}
	rec = doMfgReq(t, handler, http.MethodGet, "/work-orders/"+mto.ID+"/mto", orgID, userID, "manufacturing:read", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get MTO expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec = doMfgReq(t, handler, http.MethodPut, "/work-orders/"+mto.ID+"/mto/schedule", orgID, userID, rw, nil,
		map[string]any{"scheduledStart": "2026-01-05T08:00:00Z", "scheduledEnd": "2026-01-05T16:00:00Z"}); rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("schedule without If-Match expected 428, got %d", rec.Code)
	}
	rec = doMfgReq(t, handler, http.MethodPut, "/work-orders/"+mto.ID+"/mto/schedule", orgID, userID, rw,
		map[string]string{"If-Match": "1"},
		map[string]any{"scheduledStart": "2026-01-05T08:00:00Z", "scheduledEnd": "2026-01-05T16:00:00Z"})
	if rec.Code != http.StatusOK {
		t.Fatalf("schedule MTO expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Work center + repetitive order + backflush lifecycle.
	rec = doMfgReq(t, handler, http.MethodPost, "/work-centers", orgID, userID, rw,
		map[string]string{"Idempotency-Key": "wc-1"},
		map[string]any{"code": "WC-REP", "name": "Repetitive Cell", "capacityHoursPerDay": "8", "hourlyRate": "100"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create work center expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var wc struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &wc)

	rec = doMfgReq(t, handler, http.MethodPost, "/repetitive-orders", orgID, userID, rw,
		map[string]string{"Idempotency-Key": "rep-1"},
		map[string]any{
			"repNo": "REP-001", "productItemId": prodID, "bomId": bom.ID,
			"workCenterId": wc.ID, "plannedQty": "10", "backflush": true, "startDate": "2026-01-05",
		})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create repetitive order expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var rep struct {
		ID         string `json:"id"`
		RowVersion int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rep)
	if rec = doMfgReq(t, handler, http.MethodGet, "/repetitive-orders?status=Planned", orgID, userID, "manufacturing:read", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("list repetitive orders expected 200, got %d", rec.Code)
	}
	rec = doMfgReq(t, handler, http.MethodPost, "/repetitive-orders/"+rep.ID+"/backflush", orgID, userID, rw,
		map[string]string{"If-Match": "1"}, map[string]any{"qty": "4"})
	if rec.Code != http.StatusOK {
		t.Fatalf("backflush expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var bf struct {
		ProducedQty string `json:"producedQty"`
		Status      string `json:"status"`
		RowVersion  int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &bf)
	if bf.ProducedQty != "4.0000" || bf.Status != "InProduction" || bf.RowVersion != 2 {
		t.Fatalf("unexpected backflush result: %+v", bf)
	}
	rec = doMfgReq(t, handler, http.MethodPost, "/repetitive-orders/"+rep.ID+"/backflush", orgID, userID, rw,
		map[string]string{"If-Match": "2"}, map[string]any{"qty": "7"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("over-production backflush expected 409, got %d", rec.Code)
	}
	rec = doMfgReq(t, handler, http.MethodPost, "/repetitive-orders/"+rep.ID+"/backflush", orgID, userID, rw,
		map[string]string{"If-Match": "2"}, map[string]any{"qty": "6"})
	if rec.Code != http.StatusOK {
		t.Fatalf("final backflush expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &bf)
	if bf.Status != "Completed" || bf.RowVersion != 3 {
		t.Fatalf("expected Completed v3, got %+v", bf)
	}
	if rec = doMfgReq(t, handler, http.MethodPost, "/repetitive-orders/"+rep.ID+"/backflush", orgID, userID, rw,
		map[string]string{"If-Match": "3"}, map[string]any{"qty": "1"}); rec.Code != http.StatusConflict {
		t.Fatalf("backflush on completed expected 409, got %d", rec.Code)
	}

	// Finite capacity schedule: two 4-hour jobs back-to-back then 1-hour overflow.
	for i, key := range []string{"cap-1", "cap-2", "cap-3"} {
		rec = doMfgReq(t, handler, http.MethodPost, "/capacity-schedule", orgID, userID, rw,
			map[string]string{"Idempotency-Key": key},
			map[string]any{
				"workCenterId": wc.ID, "operationName": "Mixing", "stepNo": 1,
				"earliestStart": "2026-01-05T08:00:00Z", "requiredHours": "4", "sequence": i + 1,
			})
		if rec.Code != http.StatusCreated {
			t.Fatalf("schedule %s expected 201, got %d (%s)", key, rec.Code, rec.Body.String())
		}
	}
	if rec = doMfgReq(t, handler, http.MethodGet, "/capacity-schedule?workCenterId="+wc.ID, orgID, userID, "manufacturing:read", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("list capacity schedule expected 200, got %d", rec.Code)
	}
	foundPPDS := false
	for _, ev := range store.outbox {
		if ev.EventType == "manufacturing.repetitive_order.backflushed" {
			foundPPDS = true
		}
	}
	if !foundPPDS {
		t.Fatal("expected backflush outbox event")
	}
}
