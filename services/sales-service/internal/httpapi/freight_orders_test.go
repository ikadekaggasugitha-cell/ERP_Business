package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
)

func TestFreightOrderLifecycleAndDeliveryEvent(t *testing.T) {
	store := newMemSalesStore()
	h := NewRouter(store, nil)

	rec := doSalesReq(t, h, http.MethodPost, "/freight-orders", `{
		"freightNo":"TM-2026-001",
		"carrierName":"Sinergi Fleet Express",
		"vehicleNo":"B 9123 ERP",
		"driverName":"Andi",
		"destinationAddress":"Jl. Sudirman Kav 52, Jakarta",
		"dispatchDate":"2026-12-09",
		"freightCost":"1250000",
		"currencyCode":"IDR",
		"deliveries":[{"deliveryId":"`+uuid.NewString()+`","weightKg":"140.500","packageCount":3}]
	}`, "sales:write", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create freight order expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var fo repository.FreightOrderDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &fo)
	if fo.Status != "Planned" || len(fo.Deliveries) != 1 {
		t.Fatalf("unexpected freight order: %+v", fo)
	}

	// Out-of-order transition Planned -> deliver fails 409
	if recBad := doSalesReq(t, h, http.MethodPost, "/freight-orders/"+fo.ID+"/deliver", "", "sales:write", ""); recBad.Code != http.StatusConflict {
		t.Fatalf("expected 409 out-of-order deliver, got %d", recBad.Code)
	}

	// Planned -> Dispatched -> InTransit -> Delivered
	for _, step := range []string{"dispatch", "in-transit", "deliver"} {
		recStep := doSalesReq(t, h, http.MethodPost, "/freight-orders/"+fo.ID+"/"+step, "", "sales:write", "")
		if recStep.Code != http.StatusOK {
			t.Fatalf("%s expected 200, got %d (%s)", step, recStep.Code, recStep.Body.String())
		}
	}
	if store.freightEvents != 1 {
		t.Fatalf("expected 1 sales.freight.delivered event, got %d", store.freightEvents)
	}
}
