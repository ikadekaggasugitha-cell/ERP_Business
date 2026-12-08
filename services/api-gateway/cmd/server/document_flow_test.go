package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/proxy"
	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/sse"
)

func TestDocumentFlowAggregationP2PAndO2C(t *testing.T) {
	router, err := proxy.NewRouter()
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	mockUpstream := func(body string) roundTripperFunc {
		return func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			rec.Header().Set("Content-Type", "application/json")
			rec.WriteHeader(http.StatusOK)
			_, _ = rec.WriteString(body)
			return rec.Result(), nil
		}
	}

	procRP, _ := router.Match("/api/v1/purchase-orders")
	procRP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/purchase-requisitions":
			return mockUpstream(`{"data":[{"id":"pr-1","prNo":"PR-2026-01","status":"Approved","neededDate":"2026-03-01"}]}`).RoundTrip(r)
		case "/purchase-orders":
			return mockUpstream(`{"data":[{"id":"po-1","poNo":"PO-2026-01","purchaseRequisitionId":"pr-1","orderDate":"2026-03-02","currencyCode":"IDR","totalAmount":"5000000.0000","status":"Received"}]}`).RoundTrip(r)
		case "/goods-receipts":
			return mockUpstream(`{"data":[{"id":"gr-1","grNo":"GR-2026-01","purchaseOrderId":"po-1","receiptDate":"2026-03-05","status":"Posted"}]}`).RoundTrip(r)
		default:
			return mockUpstream(`{"data":[]}`).RoundTrip(r)
		}
	})
	apRP, _ := router.Match("/api/v1/vendor-invoices")
	apRP.Transport = mockUpstream(`{"data":[{"id":"ap-1","invoiceNo":"AP-2026-01","invoiceDate":"2026-03-06","currencyCode":"IDR","totalAmount":"5000000.0000","goodsReceiptRef":"GR-2026-01","purchaseOrderRef":"PO-2026-01","glJournalRef":"JV-AP-01","status":"Settled"}]}`)

	trsRP, _ := router.Match("/api/v1/payments")
	trsRP.Transport = mockUpstream(`{"data":[{"id":"pay-1","paymentNo":"PAY-2026-01","paymentType":"Outgoing","amount":"5000000.0000","paymentDate":"2026-03-07","status":"Settled","externalRef":"AP-2026-01","glJournalRef":"JV-PAY-01"},{"id":"pay-2","paymentNo":"REC-2026-01","paymentType":"Incoming","amount":"8000000.0000","paymentDate":"2026-03-10","status":"Settled","externalRef":"AR-2026-01","glJournalRef":"JV-AR-01"}]}`)

	glRP, _ := router.Match("/api/v1/journal-entries")
	glRP.Transport = mockUpstream(`{"data":[{"id":"gl-1","journalNo":"JV-PAY-01","postingDate":"2026-03-07","currencyCode":"IDR","totalDebit":"5000000.0000","sourceDocumentRef":"PAY-2026-01","status":"Posted"},{"id":"gl-2","journalNo":"JV-AR-01","postingDate":"2026-03-10","currencyCode":"IDR","totalDebit":"8000000.0000","sourceDocumentRef":"AR-2026-01","status":"Posted"}]}`)

	salesRP, _ := router.Match("/api/v1/sales-orders")
	salesRP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/sales-quotations":
			return mockUpstream(`{"data":[{"id":"sq-1","quotationNo":"SQ-2026-01","quotationDate":"2026-03-08","currencyCode":"IDR","totalAmount":"8000000.0000","status":"Converted","salesOrderId":"so-1"}]}`).RoundTrip(r)
		case "/sales-orders":
			return mockUpstream(`{"data":[{"id":"so-1","soNo":"SO-2026-01","quotationId":"sq-1","orderDate":"2026-03-09","currencyCode":"IDR","totalAmount":"8000000.0000","status":"Delivered"}]}`).RoundTrip(r)
		case "/deliveries":
			return mockUpstream(`{"data":[{"id":"dlv-1","deliveryNo":"DO-2026-01","salesOrderId":"so-1","deliveryDate":"2026-03-09","status":"Delivered"}]}`).RoundTrip(r)
		default:
			return mockUpstream(`{"data":[]}`).RoundTrip(r)
		}
	})
	arRP, _ := router.Match("/api/v1/customer-invoices")
	arRP.Transport = mockUpstream(`{"data":[{"id":"ar-1","invoiceNo":"AR-2026-01","invoiceDate":"2026-03-10","currencyCode":"IDR","totalAmount":"8000000.0000","salesOrderRef":"SO-2026-01","deliveryRef":"DO-2026-01","glJournalRef":"JV-AR-01","status":"Paid"}]}`)

	secret := []byte("test-gateway-secret")
	mux := newGatewayMux(router, sse.NewHub(), secret, true, false)

	// 1. Unauthenticated rejected with 401
	unauth := httptest.NewRequest(http.MethodGet, "/api/v1/document-flow?flow=P2P&type=PO&id=po-1", nil)
	unauthRec := httptest.NewRecorder()
	mux.ServeHTTP(unauthRec, unauth)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", unauthRec.Code)
	}

	// Obtain JWT via login
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin.finance","password":"dev","orgCode":"HLD-01"}`))
	loginRec := httptest.NewRecorder()
	mux.ServeHTTP(loginRec, loginReq)
	var loginResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginResp)

	// 2. P2P stitch (PR -> PO -> GR -> AP -> PAYMENT -> GL)
	p2pReq := httptest.NewRequest(http.MethodGet, "/api/v1/document-flow?flow=P2P&type=PO&id=po-1", nil)
	p2pReq.Header.Set("Authorization", "Bearer "+loginResp.Token)
	p2pRec := httptest.NewRecorder()
	mux.ServeHTTP(p2pRec, p2pReq)
	if p2pRec.Code != http.StatusOK {
		t.Fatalf("expected 200 P2P flow, got %d %s", p2pRec.Code, p2pRec.Body.String())
	}
	var p2p documentFlowResponse
	if err := json.Unmarshal(p2pRec.Body.Bytes(), &p2p); err != nil {
		t.Fatalf("unmarshal p2p: %v", err)
	}
	if len(p2p.Nodes) != 6 || p2p.Nodes[0].DocType != "PR" || p2p.Nodes[1].IsCurrent != true || p2p.Nodes[5].DocType != "GL" || len(p2p.Edges) != 5 {
		t.Fatalf("unexpected P2P graph: %+v", p2p)
	}

	// 3. O2C stitch (SQ -> SO -> DLV -> AR -> PAYMENT -> GL)
	o2cReq := httptest.NewRequest(http.MethodGet, "/api/v1/document-flow?flow=O2C&type=AR&id=ar-1", nil)
	o2cReq.Header.Set("Authorization", "Bearer "+loginResp.Token)
	o2cRec := httptest.NewRecorder()
	mux.ServeHTTP(o2cRec, o2cReq)
	if o2cRec.Code != http.StatusOK {
		t.Fatalf("expected 200 O2C flow, got %d %s", o2cRec.Code, o2cRec.Body.String())
	}
	var o2c documentFlowResponse
	if err := json.Unmarshal(o2cRec.Body.Bytes(), &o2c); err != nil {
		t.Fatalf("unmarshal o2c: %v", err)
	}
	if len(o2c.Nodes) != 6 || o2c.Nodes[0].DocType != "SQ" || o2c.Nodes[3].IsCurrent != true || o2c.Nodes[5].DocType != "GL" {
		t.Fatalf("unexpected O2C graph: %+v", o2c)
	}
}
