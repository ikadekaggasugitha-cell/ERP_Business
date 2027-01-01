package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestSalesCCMBillingDropShip(t *testing.T) {
	store := newMemSalesStore()
	h := httpx.Middleware(NewRouter(store, nil))
	rw := "sales:read,sales:write"
	ro := "sales:read"
	customerID := uuid.NewString()

	// Condition contract create/validation/duplicate/list/get/settle
	if rr := doSalesReq(t, h, http.MethodPost, "/condition-contracts", `{"contractNo":"CC-1","name":"Rebate Q1","customerId":"`+customerID+`","conditionType":"Rebate","ratePct":"2.5","validFrom":"2026-01-01","validTo":"2026-12-31"}`, rw, ""); rr.Code != http.StatusCreated {
		t.Fatalf("create contract expected 201, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/condition-contracts", `{"contractNo":"CC-1","name":"Dup","customerId":"`+customerID+`","conditionType":"Rebate","ratePct":"2.5","validFrom":"2026-01-01"}`, rw, ""); rr.Code != http.StatusConflict {
		t.Fatalf("duplicate contract expected 409, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/condition-contracts", `{"contractNo":"CC-BAD","name":"Bad","customerId":"`+customerID+`","conditionType":"Rebate","ratePct":"-1","validFrom":"2026-01-01"}`, rw, ""); rr.Code != http.StatusBadRequest {
		t.Fatalf("negative rate expected 400, got %d", rr.Code)
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/condition-contracts", `{"contractNo":"CC-DATE","name":"Bad","customerId":"`+customerID+`","conditionType":"Rebate","ratePct":"1","validFrom":"2026-05-01","validTo":"2026-04-01"}`, rw, ""); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid validTo expected 400, got %d", rr.Code)
	}
	rrList := doSalesReq(t, h, http.MethodGet, "/condition-contracts?customerId="+customerID, "", ro, "")
	if rrList.Code != http.StatusOK {
		t.Fatalf("list contracts expected 200, got %d", rrList.Code)
	}
	var listEnv struct {
		Data []struct {
			ID         string `json:"id"`
			RatePct    string `json:"ratePct"`
			RowVersion int32  `json:"rowVersion"`
		} `json:"data"`
		Page struct {
			Total int `json:"total"`
		} `json:"page"`
	}
	_ = json.Unmarshal(rrList.Body.Bytes(), &listEnv)
	if len(listEnv.Data) != 1 || listEnv.Data[0].RatePct != "2.500000" {
		t.Fatalf("unexpected contract list: %s", rrList.Body.String())
	}
	ccID := listEnv.Data[0].ID
	if rr := doSalesReq(t, h, http.MethodPost, "/condition-contracts/"+ccID+"/settle", `{"baseAmount":"1000000"}`, rw, ""); rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("settle without If-Match expected 428, got %d", rr.Code)
	}
	rrSettle := doSalesReq(t, h, http.MethodPost, "/condition-contracts/"+ccID+"/settle", `{"baseAmount":"1000000"}`, rw, `"1"`)
	if rrSettle.Code != http.StatusOK {
		t.Fatalf("settle expected 200, got %d body=%s", rrSettle.Code, rrSettle.Body.String())
	}
	var settled struct {
		Status        string `json:"status"`
		SettledAmount string `json:"settledAmount"`
		RowVersion    int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(rrSettle.Body.Bytes(), &settled)
	if settled.Status != "Settled" || settled.SettledAmount != "25000.0000" || settled.RowVersion != 2 {
		t.Fatalf("unexpected settle result: %+v", settled)
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/condition-contracts/"+ccID+"/settle", `{"baseAmount":"1000"}`, rw, `"2"`); rr.Code != http.StatusConflict {
		t.Fatalf("re-settle inactive expected 409, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doSalesReq(t, h, http.MethodGet, "/condition-contracts/"+ccID, "", ro, ""); rr.Code != http.StatusOK {
		t.Fatalf("get contract expected 200, got %d", rr.Code)
	}

	// Drop-ship update on Draft sales order
	rrSO := doSalesReq(t, h, http.MethodPost, "/sales-orders", `{"soNo":"SO-DS-1","customerId":"`+customerID+`","orderDate":"2026-05-01","currencyCode":"IDR","totalAmount":"100000.0000","lines":[{"lineNo":1,"itemId":"`+uuid.NewString()+`","orderQty":"2","unitPrice":"50000"}]}`, rw, "")
	if rrSO.Code != http.StatusCreated {
		t.Fatalf("create SO expected 201, got %d body=%s", rrSO.Code, rrSO.Body.String())
	}
	var soResp struct {
		ID         string `json:"id"`
		RowVersion int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(rrSO.Body.Bytes(), &soResp)
	vendorID := uuid.NewString()
	rrDS := doSalesReq(t, h, http.MethodPut, "/sales-orders/"+soResp.ID+"/drop-ship", `{"orderType":"DropShip","shipToCustomerId":"`+customerID+`","vendorId":"`+vendorID+`"}`, rw, `"1"`)
	if rrDS.Code != http.StatusOK {
		t.Fatalf("drop-ship update expected 200, got %d body=%s", rrDS.Code, rrDS.Body.String())
	}
	var dropRes struct {
		OrderType  string `json:"orderType"`
		VendorID   string `json:"vendorId"`
		RowVersion int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(rrDS.Body.Bytes(), &dropRes)
	if dropRes.OrderType != "DropShip" || dropRes.VendorID != vendorID || dropRes.RowVersion != 2 {
		t.Fatalf("unexpected drop-ship result: %+v", dropRes)
	}
	if rr := doSalesReq(t, h, http.MethodPut, "/sales-orders/"+soResp.ID+"/drop-ship", `{"orderType":"Standard"}`, rw, `"2"`); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid orderType expected 400, got %d", rr.Code)
	}

	// Billing plan create/installments/cancel
	rrPlan := doSalesReq(t, h, http.MethodPost, "/billing-plans", `{"planNo":"BP-1","salesOrderId":"`+soResp.ID+`","customerId":"`+customerID+`","totalAmount":"100","installmentCount":3,"frequency":"Monthly","startDate":"2026-06-01","currencyCode":"IDR"}`, rw, "")
	if rrPlan.Code != http.StatusCreated {
		t.Fatalf("create billing plan expected 201, got %d body=%s", rrPlan.Code, rrPlan.Body.String())
	}
	var plan struct {
		ID       string `json:"id"`
		Schedule []struct {
			InstallmentNo int32  `json:"installmentNo"`
			DueDate       string `json:"dueDate"`
			Amount        string `json:"amount"`
		} `json:"schedule"`
		RowVersion int32  `json:"rowVersion"`
		Status     string `json:"status"`
	}
	_ = json.Unmarshal(rrPlan.Body.Bytes(), &plan)
	if len(plan.Schedule) != 3 || plan.Schedule[0].Amount != "33.3333" || plan.Schedule[2].Amount != "33.3334" {
		t.Fatalf("unexpected schedule: %+v", plan.Schedule)
	}
	if plan.Schedule[1].DueDate != "2026-07-01" {
		t.Fatalf("unexpected due date: %+v", plan.Schedule[1])
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/billing-plans", `{"planNo":"BP-BAD","salesOrderId":"`+soResp.ID+`","customerId":"`+customerID+`","totalAmount":"100","installmentCount":0,"frequency":"Monthly","startDate":"2026-06-01"}`, rw, ""); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid installmentCount expected 400, got %d", rr.Code)
	}
	if rr := doSalesReq(t, h, http.MethodGet, "/billing-plans/"+plan.ID, "", ro, ""); rr.Code != http.StatusOK {
		t.Fatalf("get billing plan expected 200, got %d", rr.Code)
	}
	if rr := doSalesReq(t, h, http.MethodGet, "/billing-plans?status=Active", "", ro, ""); rr.Code != http.StatusOK {
		t.Fatalf("list billing plans expected 200, got %d", rr.Code)
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/billing-plans/"+plan.ID+"/cancel", "", rw, `"1"`); rr.Code != http.StatusOK {
		t.Fatalf("cancel billing plan expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doSalesReq(t, h, http.MethodPost, "/billing-plans/"+plan.ID+"/cancel", "", rw, `"2"`); rr.Code != http.StatusConflict {
		t.Fatalf("re-cancel billing plan expected 409, got %d", rr.Code)
	}
}
