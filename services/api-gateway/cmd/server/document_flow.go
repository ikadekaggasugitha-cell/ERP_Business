package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/proxy"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/telemetry"
)

type documentFlowNode struct {
	ID         string `json:"id"`
	Stage      int    `json:"stage"`
	ModuleCode string `json:"moduleCode"`
	DocType    string `json:"docType"`
	DocNo      string `json:"docNo"`
	Status     string `json:"status"`
	Date       string `json:"date,omitempty"`
	Amount     string `json:"amount,omitempty"`
	Currency   string `json:"currency,omitempty"`
	Route      string `json:"route"`
	IsCurrent  bool   `json:"isCurrent"`
}

type documentFlowEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Relation string `json:"relation"`
}

type documentFlowResponse struct {
	Flow     string             `json:"flow"`
	RootType string             `json:"rootType"`
	RootRef  string             `json:"rootRef"`
	Nodes    []documentFlowNode `json:"nodes"`
	Edges    []documentFlowEdge `json:"edges"`
}

type dfPR struct {
	ID         string `json:"id"`
	PrNo       string `json:"prNo"`
	NeededDate string `json:"neededDate"`
	Status     string `json:"status"`
}

type dfPO struct {
	ID                    string `json:"id"`
	PoNo                  string `json:"poNo"`
	PurchaseRequisitionID string `json:"purchaseRequisitionId"`
	OrderDate             string `json:"orderDate"`
	CurrencyCode          string `json:"currencyCode"`
	TotalAmount           string `json:"totalAmount"`
	Status                string `json:"status"`
}

type dfGR struct {
	ID              string `json:"id"`
	GrNo            string `json:"grNo"`
	PurchaseOrderID string `json:"purchaseOrderId"`
	ReceiptDate     string `json:"receiptDate"`
	Status          string `json:"status"`
}

type dfAP struct {
	ID               string `json:"id"`
	InvoiceNo        string `json:"invoiceNo"`
	InvoiceDate      string `json:"invoiceDate"`
	CurrencyCode     string `json:"currencyCode"`
	TotalAmount      string `json:"totalAmount"`
	GoodsReceiptRef  string `json:"goodsReceiptRef"`
	PurchaseOrderRef string `json:"purchaseOrderRef"`
	GlJournalRef     string `json:"glJournalRef"`
	Status           string `json:"status"`
}

type dfSQ struct {
	ID            string `json:"id"`
	QuotationNo   string `json:"quotationNo"`
	QuotationDate string `json:"quotationDate"`
	CurrencyCode  string `json:"currencyCode"`
	TotalAmount   string `json:"totalAmount"`
	Status        string `json:"status"`
	SalesOrderID  string `json:"salesOrderId"`
}

type dfSO struct {
	ID           string `json:"id"`
	SoNo         string `json:"soNo"`
	QuotationID  string `json:"quotationId"`
	OrderDate    string `json:"orderDate"`
	CurrencyCode string `json:"currencyCode"`
	TotalAmount  string `json:"totalAmount"`
	Status       string `json:"status"`
}

type dfDLV struct {
	ID           string `json:"id"`
	DeliveryNo   string `json:"deliveryNo"`
	SalesOrderID string `json:"salesOrderId"`
	DeliveryDate string `json:"deliveryDate"`
	Status       string `json:"status"`
}

type dfAR struct {
	ID            string `json:"id"`
	InvoiceNo     string `json:"invoiceNo"`
	InvoiceDate   string `json:"invoiceDate"`
	CurrencyCode  string `json:"currencyCode"`
	TotalAmount   string `json:"totalAmount"`
	SalesOrderRef string `json:"salesOrderRef"`
	DeliveryRef   string `json:"deliveryRef"`
	GlJournalRef  string `json:"glJournalRef"`
	Status        string `json:"status"`
}

type dfPayment struct {
	ID           string `json:"id"`
	PaymentNo    string `json:"paymentNo"`
	PaymentType  string `json:"paymentType"`
	Amount       string `json:"amount"`
	PaymentDate  string `json:"paymentDate"`
	Status       string `json:"status"`
	ExternalRef  string `json:"externalRef"`
	GlJournalRef string `json:"glJournalRef"`
}

type dfJournal struct {
	ID                string `json:"id"`
	JournalNo         string `json:"journalNo"`
	PostingDate       string `json:"postingDate"`
	CurrencyCode      string `json:"currencyCode"`
	TotalDebit        string `json:"totalDebit"`
	SourceModule      string `json:"sourceModule"`
	SourceDocumentRef string `json:"sourceDocumentRef"`
	Status            string `json:"status"`
}

func handleDocumentFlow(router *proxy.Router, rt *authRuntime, jwtSecret []byte, allowAnon bool) http.HandlerFunc {
	hmacSecret := gatewayHMACSecret(jwtSecret)
	return func(w http.ResponseWriter, r *http.Request) {
		_, childTC := telemetry.ExtractOrGenerate(r.Header)
		r.Header.Set(telemetry.HeaderTraceparent, childTC.String())
		w.Header().Set(telemetry.HeaderTraceparent, childTC.String())

		if !authorizeAndSignGatewayRequest(w, r, rt, jwtSecret, allowAnon) {
			return
		}

		q := r.URL.Query()
		docType := strings.ToUpper(strings.TrimSpace(q.Get("type")))
		docID := strings.TrimSpace(q.Get("id"))
		docRef := strings.TrimSpace(q.Get("ref"))
		flow := strings.ToUpper(strings.TrimSpace(q.Get("flow")))
		if flow == "" {
			switch docType {
			case "SQ", "SO", "DLV", "AR":
				flow = "O2C"
			default:
				flow = "P2P"
			}
		}
		if docType == "" {
			if flow == "O2C" {
				docType = "SO"
			} else {
				docType = "PO"
			}
		}
		if docID == "" && docRef == "" {
			writeErr(w, http.StatusBadRequest, "MISSING_DOCUMENT_REF", "Either id or ref query parameter is required", r.Header.Get("X-Correlation-Id"))
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		var resp documentFlowResponse
		if flow == "O2C" {
			resp = buildO2CFlow(ctx, router, r, hmacSecret, docType, docID, docRef)
		} else {
			resp = buildP2PFlow(ctx, router, r, hmacSecret, docType, docID, docRef)
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func fetchUpstreamList[T any](ctx context.Context, router *proxy.Router, origReq *http.Request, hmacSecret []byte, envKey, path string) []T {
	target, tr, ok := router.TargetAndTransport(envKey)
	if !ok || target == nil {
		return nil
	}
	u := target.ResolveReference(&url.URL{Path: path, RawQuery: "size=100"})
	if idx := strings.Index(path, "?"); idx >= 0 {
		u = target.ResolveReference(&url.URL{Path: path[:idx], RawQuery: path[idx+1:]})
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil
	}
	for _, h := range []string{
		"X-Organization-Id",
		"X-Org-Scope",
		"X-User-Id",
		"X-Roles",
		"X-Admin-Tier",
		"X-Permissions",
		"X-Correlation-Id",
		telemetry.HeaderTraceparent,
	} {
		if v := origReq.Header.Get(h); v != "" {
			req.Header.Set(h, v)
		}
	}
	httpx.SignGatewayRequest(req, hmacSecret)

	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil
	}
	var env struct {
		Data []T `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil
	}
	return env.Data
}

func buildP2PFlow(ctx context.Context, router *proxy.Router, origReq *http.Request, hmacSecret []byte, docType, docID, docRef string) documentFlowResponse {
	var (
		prs      []dfPR
		pos      []dfPO
		grs      []dfGR
		aps      []dfAP
		payments []dfPayment
		journals []dfJournal
		wg       sync.WaitGroup
	)
	wg.Add(6)
	go func() { defer wg.Done(); prs = fetchUpstreamList[dfPR](ctx, router, origReq, hmacSecret, "PROCUREMENT_SERVICE_URL", "/purchase-requisitions") }()
	go func() { defer wg.Done(); pos = fetchUpstreamList[dfPO](ctx, router, origReq, hmacSecret, "PROCUREMENT_SERVICE_URL", "/purchase-orders") }()
	go func() { defer wg.Done(); grs = fetchUpstreamList[dfGR](ctx, router, origReq, hmacSecret, "PROCUREMENT_SERVICE_URL", "/goods-receipts") }()
	go func() { defer wg.Done(); aps = fetchUpstreamList[dfAP](ctx, router, origReq, hmacSecret, "AP_SERVICE_URL", "/vendor-invoices") }()
	go func() { defer wg.Done(); payments = fetchUpstreamList[dfPayment](ctx, router, origReq, hmacSecret, "TREASURY_SERVICE_URL", "/payments") }()
	go func() { defer wg.Done(); journals = fetchUpstreamList[dfJournal](ctx, router, origReq, hmacSecret, "GL_SERVICE_URL", "/journal-entries") }()
	wg.Wait()

	var matchedPR *dfPR
	var matchedPO *dfPO
	var matchedGR *dfGR
	var matchedAP *dfAP
	var matchedPay *dfPayment
	var matchedGL *dfJournal

	switch docType {
	case "PR":
		for i := range prs {
			if matchIDOrRef(prs[i].ID, prs[i].PrNo, docID, docRef) {
				matchedPR = &prs[i]
				break
			}
		}
	case "PO":
		for i := range pos {
			if matchIDOrRef(pos[i].ID, pos[i].PoNo, docID, docRef) {
				matchedPO = &pos[i]
				break
			}
		}
	case "GR":
		for i := range grs {
			if matchIDOrRef(grs[i].ID, grs[i].GrNo, docID, docRef) {
				matchedGR = &grs[i]
				break
			}
		}
	case "AP":
		for i := range aps {
			if matchIDOrRef(aps[i].ID, aps[i].InvoiceNo, docID, docRef) {
				matchedAP = &aps[i]
				break
			}
		}
	case "PAYMENT":
		for i := range payments {
			if matchIDOrRef(payments[i].ID, payments[i].PaymentNo, docID, docRef) {
				matchedPay = &payments[i]
				break
			}
		}
	case "GL":
		for i := range journals {
			if matchIDOrRef(journals[i].ID, journals[i].JournalNo, docID, docRef) {
				matchedGL = &journals[i]
				break
			}
		}
	}

	// Propagate backward & forward across P2P stages.
	if matchedPay != nil && matchedAP == nil {
		for i := range aps {
			if matchContainsRef(matchedPay.ExternalRef, aps[i].ID, aps[i].InvoiceNo) {
				matchedAP = &aps[i]
				break
			}
		}
	}
	if matchedGL != nil && matchedAP == nil {
		for i := range aps {
			if matchRef(aps[i].GlJournalRef, matchedGL.JournalNo, matchedGL.ID) ||
				matchContainsRef(matchedGL.SourceDocumentRef, aps[i].ID, aps[i].InvoiceNo) {
				matchedAP = &aps[i]
				break
			}
		}
	}
	if matchedAP != nil && matchedGR == nil {
		for i := range grs {
			if matchRef(matchedAP.GoodsReceiptRef, grs[i].ID, grs[i].GrNo) {
				matchedGR = &grs[i]
				break
			}
		}
	}
	if matchedAP != nil && matchedPO == nil && matchedAP.PurchaseOrderRef != "" {
		for i := range pos {
			if matchRef(matchedAP.PurchaseOrderRef, pos[i].ID, pos[i].PoNo) {
				matchedPO = &pos[i]
				break
			}
		}
	}
	if matchedGR != nil && matchedPO == nil && matchedGR.PurchaseOrderID != "" {
		for i := range pos {
			if pos[i].ID == matchedGR.PurchaseOrderID {
				matchedPO = &pos[i]
				break
			}
		}
	}
	if matchedPO != nil && matchedPR == nil && matchedPO.PurchaseRequisitionID != "" {
		for i := range prs {
			if prs[i].ID == matchedPO.PurchaseRequisitionID {
				matchedPR = &prs[i]
				break
			}
		}
	}
	// Forward expansion from PR/PO/GR
	if matchedPR != nil && matchedPO == nil {
		for i := range pos {
			if pos[i].PurchaseRequisitionID == matchedPR.ID {
				matchedPO = &pos[i]
				break
			}
		}
	}
	if matchedPO != nil && matchedGR == nil {
		for i := range grs {
			if grs[i].PurchaseOrderID == matchedPO.ID {
				matchedGR = &grs[i]
				break
			}
		}
	}
	if matchedAP == nil && (matchedGR != nil || matchedPO != nil) {
		for i := range aps {
			if (matchedGR != nil && matchRef(aps[i].GoodsReceiptRef, matchedGR.ID, matchedGR.GrNo)) ||
				(matchedPO != nil && matchRef(aps[i].PurchaseOrderRef, matchedPO.ID, matchedPO.PoNo)) {
				matchedAP = &aps[i]
				break
			}
		}
	}
	if matchedPay == nil && matchedAP != nil {
		for i := range payments {
			if matchContainsRef(payments[i].ExternalRef, matchedAP.ID, matchedAP.InvoiceNo) {
				matchedPay = &payments[i]
				break
			}
		}
	}
	if matchedGL == nil {
		for i := range journals {
			j := &journals[i]
			if (matchedPay != nil && (matchRef(matchedPay.GlJournalRef, j.JournalNo, j.ID) || matchContainsRef(j.SourceDocumentRef, matchedPay.ID, matchedPay.PaymentNo))) ||
				(matchedAP != nil && (matchRef(matchedAP.GlJournalRef, j.JournalNo, j.ID) || matchContainsRef(j.SourceDocumentRef, matchedAP.ID, matchedAP.InvoiceNo))) ||
				(matchedGR != nil && matchContainsRef(j.SourceDocumentRef, matchedGR.ID, matchedGR.GrNo)) {
				matchedGL = j
				break
			}
		}
	}

	nodes := make([]documentFlowNode, 0, 6)
	stage := 1
	if matchedPR != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedPR.ID, Stage: stage, ModuleCode: "MM-PUR", DocType: "PR",
			DocNo: matchedPR.PrNo, Status: matchedPR.Status, Date: matchedPR.NeededDate,
			Route: "/procurement", IsCurrent: docType == "PR" && matchIDOrRef(matchedPR.ID, matchedPR.PrNo, docID, docRef),
		})
		stage++
	}
	if matchedPO != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedPO.ID, Stage: stage, ModuleCode: "MM-PUR", DocType: "PO",
			DocNo: matchedPO.PoNo, Status: matchedPO.Status, Date: matchedPO.OrderDate,
			Amount: matchedPO.TotalAmount, Currency: matchedPO.CurrencyCode,
			Route: "/procurement", IsCurrent: docType == "PO" && matchIDOrRef(matchedPO.ID, matchedPO.PoNo, docID, docRef),
		})
		stage++
	}
	if matchedGR != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedGR.ID, Stage: stage, ModuleCode: "MM-PUR", DocType: "GR",
			DocNo: matchedGR.GrNo, Status: matchedGR.Status, Date: matchedGR.ReceiptDate,
			Route: "/procurement", IsCurrent: docType == "GR" && matchIDOrRef(matchedGR.ID, matchedGR.GrNo, docID, docRef),
		})
		stage++
	}
	if matchedAP != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedAP.ID, Stage: stage, ModuleCode: "FI-AP", DocType: "AP",
			DocNo: matchedAP.InvoiceNo, Status: matchedAP.Status, Date: matchedAP.InvoiceDate,
			Amount: matchedAP.TotalAmount, Currency: matchedAP.CurrencyCode,
			Route: "/ap", IsCurrent: docType == "AP" && matchIDOrRef(matchedAP.ID, matchedAP.InvoiceNo, docID, docRef),
		})
		stage++
	}
	if matchedPay != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedPay.ID, Stage: stage, ModuleCode: "FI-BL", DocType: "PAYMENT",
			DocNo: matchedPay.PaymentNo, Status: matchedPay.Status, Date: matchedPay.PaymentDate,
			Amount: matchedPay.Amount, Currency: "IDR",
			Route: "/treasury", IsCurrent: docType == "PAYMENT" && matchIDOrRef(matchedPay.ID, matchedPay.PaymentNo, docID, docRef),
		})
		stage++
	}
	if matchedGL != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedGL.ID, Stage: stage, ModuleCode: "FI-GL", DocType: "GL",
			DocNo: matchedGL.JournalNo, Status: matchedGL.Status, Date: matchedGL.PostingDate,
			Amount: matchedGL.TotalDebit, Currency: matchedGL.CurrencyCode,
			Route: "/journals", IsCurrent: docType == "GL" && matchIDOrRef(matchedGL.ID, matchedGL.JournalNo, docID, docRef),
		})
	}

	rootRef := httpx.FirstNonEmpty(docRef, docID)
	return documentFlowResponse{
		Flow:     "P2P",
		RootType: docType,
		RootRef:  rootRef,
		Nodes:    nodes,
		Edges:    buildSequentialEdges(nodes),
	}
}

func buildO2CFlow(ctx context.Context, router *proxy.Router, origReq *http.Request, hmacSecret []byte, docType, docID, docRef string) documentFlowResponse {
	var (
		sqs      []dfSQ
		sos      []dfSO
		dlvs     []dfDLV
		ars      []dfAR
		payments []dfPayment
		journals []dfJournal
		wg       sync.WaitGroup
	)
	wg.Add(6)
	go func() { defer wg.Done(); sqs = fetchUpstreamList[dfSQ](ctx, router, origReq, hmacSecret, "SALES_SERVICE_URL", "/sales-quotations") }()
	go func() { defer wg.Done(); sos = fetchUpstreamList[dfSO](ctx, router, origReq, hmacSecret, "SALES_SERVICE_URL", "/sales-orders") }()
	go func() { defer wg.Done(); dlvs = fetchUpstreamList[dfDLV](ctx, router, origReq, hmacSecret, "SALES_SERVICE_URL", "/deliveries") }()
	go func() { defer wg.Done(); ars = fetchUpstreamList[dfAR](ctx, router, origReq, hmacSecret, "AR_SERVICE_URL", "/customer-invoices") }()
	go func() { defer wg.Done(); payments = fetchUpstreamList[dfPayment](ctx, router, origReq, hmacSecret, "TREASURY_SERVICE_URL", "/payments") }()
	go func() { defer wg.Done(); journals = fetchUpstreamList[dfJournal](ctx, router, origReq, hmacSecret, "GL_SERVICE_URL", "/journal-entries") }()
	wg.Wait()

	var matchedSQ *dfSQ
	var matchedSO *dfSO
	var matchedDLV *dfDLV
	var matchedAR *dfAR
	var matchedPay *dfPayment
	var matchedGL *dfJournal

	switch docType {
	case "SQ":
		for i := range sqs {
			if matchIDOrRef(sqs[i].ID, sqs[i].QuotationNo, docID, docRef) {
				matchedSQ = &sqs[i]
				break
			}
		}
	case "SO":
		for i := range sos {
			if matchIDOrRef(sos[i].ID, sos[i].SoNo, docID, docRef) {
				matchedSO = &sos[i]
				break
			}
		}
	case "DLV":
		for i := range dlvs {
			if matchIDOrRef(dlvs[i].ID, dlvs[i].DeliveryNo, docID, docRef) {
				matchedDLV = &dlvs[i]
				break
			}
		}
	case "AR":
		for i := range ars {
			if matchIDOrRef(ars[i].ID, ars[i].InvoiceNo, docID, docRef) {
				matchedAR = &ars[i]
				break
			}
		}
	case "PAYMENT":
		for i := range payments {
			if matchIDOrRef(payments[i].ID, payments[i].PaymentNo, docID, docRef) {
				matchedPay = &payments[i]
				break
			}
		}
	case "GL":
		for i := range journals {
			if matchIDOrRef(journals[i].ID, journals[i].JournalNo, docID, docRef) {
				matchedGL = &journals[i]
				break
			}
		}
	}

	if matchedPay != nil && matchedAR == nil {
		for i := range ars {
			if matchContainsRef(matchedPay.ExternalRef, ars[i].ID, ars[i].InvoiceNo) {
				matchedAR = &ars[i]
				break
			}
		}
	}
	if matchedGL != nil && matchedAR == nil {
		for i := range ars {
			if matchRef(ars[i].GlJournalRef, matchedGL.JournalNo, matchedGL.ID) ||
				matchContainsRef(matchedGL.SourceDocumentRef, ars[i].ID, ars[i].InvoiceNo) {
				matchedAR = &ars[i]
				break
			}
		}
	}
	if matchedAR != nil && matchedDLV == nil && matchedAR.DeliveryRef != "" {
		for i := range dlvs {
			if matchRef(matchedAR.DeliveryRef, dlvs[i].ID, dlvs[i].DeliveryNo) {
				matchedDLV = &dlvs[i]
				break
			}
		}
	}
	if matchedAR != nil && matchedSO == nil && matchedAR.SalesOrderRef != "" {
		for i := range sos {
			if matchRef(matchedAR.SalesOrderRef, sos[i].ID, sos[i].SoNo) {
				matchedSO = &sos[i]
				break
			}
		}
	}
	if matchedDLV != nil && matchedSO == nil && matchedDLV.SalesOrderID != "" {
		for i := range sos {
			if sos[i].ID == matchedDLV.SalesOrderID {
				matchedSO = &sos[i]
				break
			}
		}
	}
	if matchedSO != nil && matchedSQ == nil {
		for i := range sqs {
			if (matchedSO.QuotationID != "" && sqs[i].ID == matchedSO.QuotationID) || sqs[i].SalesOrderID == matchedSO.ID {
				matchedSQ = &sqs[i]
				break
			}
		}
	}
	// Forward expansion
	if matchedSQ != nil && matchedSO == nil && matchedSQ.SalesOrderID != "" {
		for i := range sos {
			if sos[i].ID == matchedSQ.SalesOrderID {
				matchedSO = &sos[i]
				break
			}
		}
	}
	if matchedSO != nil && matchedDLV == nil {
		for i := range dlvs {
			if dlvs[i].SalesOrderID == matchedSO.ID {
				matchedDLV = &dlvs[i]
				break
			}
		}
	}
	if matchedAR == nil && (matchedDLV != nil || matchedSO != nil) {
		for i := range ars {
			if (matchedDLV != nil && matchRef(ars[i].DeliveryRef, matchedDLV.ID, matchedDLV.DeliveryNo)) ||
				(matchedSO != nil && matchRef(ars[i].SalesOrderRef, matchedSO.ID, matchedSO.SoNo)) {
				matchedAR = &ars[i]
				break
			}
		}
	}
	if matchedPay == nil && matchedAR != nil {
		for i := range payments {
			if matchContainsRef(payments[i].ExternalRef, matchedAR.ID, matchedAR.InvoiceNo) {
				matchedPay = &payments[i]
				break
			}
		}
	}
	if matchedGL == nil {
		for i := range journals {
			j := &journals[i]
			if (matchedPay != nil && (matchRef(matchedPay.GlJournalRef, j.JournalNo, j.ID) || matchContainsRef(j.SourceDocumentRef, matchedPay.ID, matchedPay.PaymentNo))) ||
				(matchedAR != nil && (matchRef(matchedAR.GlJournalRef, j.JournalNo, j.ID) || matchContainsRef(j.SourceDocumentRef, matchedAR.ID, matchedAR.InvoiceNo))) ||
				(matchedDLV != nil && matchContainsRef(j.SourceDocumentRef, matchedDLV.ID, matchedDLV.DeliveryNo)) {
				matchedGL = j
				break
			}
		}
	}

	nodes := make([]documentFlowNode, 0, 6)
	stage := 1
	if matchedSQ != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedSQ.ID, Stage: stage, ModuleCode: "SD", DocType: "SQ",
			DocNo: matchedSQ.QuotationNo, Status: matchedSQ.Status, Date: matchedSQ.QuotationDate,
			Amount: matchedSQ.TotalAmount, Currency: matchedSQ.CurrencyCode,
			Route: "/sales", IsCurrent: docType == "SQ" && matchIDOrRef(matchedSQ.ID, matchedSQ.QuotationNo, docID, docRef),
		})
		stage++
	}
	if matchedSO != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedSO.ID, Stage: stage, ModuleCode: "SD", DocType: "SO",
			DocNo: matchedSO.SoNo, Status: matchedSO.Status, Date: matchedSO.OrderDate,
			Amount: matchedSO.TotalAmount, Currency: matchedSO.CurrencyCode,
			Route: "/sales", IsCurrent: docType == "SO" && matchIDOrRef(matchedSO.ID, matchedSO.SoNo, docID, docRef),
		})
		stage++
	}
	if matchedDLV != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedDLV.ID, Stage: stage, ModuleCode: "SD", DocType: "DLV",
			DocNo: matchedDLV.DeliveryNo, Status: matchedDLV.Status, Date: matchedDLV.DeliveryDate,
			Route: "/sales", IsCurrent: docType == "DLV" && matchIDOrRef(matchedDLV.ID, matchedDLV.DeliveryNo, docID, docRef),
		})
		stage++
	}
	if matchedAR != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedAR.ID, Stage: stage, ModuleCode: "FI-AR", DocType: "AR",
			DocNo: matchedAR.InvoiceNo, Status: matchedAR.Status, Date: matchedAR.InvoiceDate,
			Amount: matchedAR.TotalAmount, Currency: matchedAR.CurrencyCode,
			Route: "/ar", IsCurrent: docType == "AR" && matchIDOrRef(matchedAR.ID, matchedAR.InvoiceNo, docID, docRef),
		})
		stage++
	}
	if matchedPay != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedPay.ID, Stage: stage, ModuleCode: "FI-BL", DocType: "PAYMENT",
			DocNo: matchedPay.PaymentNo, Status: matchedPay.Status, Date: matchedPay.PaymentDate,
			Amount: matchedPay.Amount, Currency: "IDR",
			Route: "/treasury", IsCurrent: docType == "PAYMENT" && matchIDOrRef(matchedPay.ID, matchedPay.PaymentNo, docID, docRef),
		})
		stage++
	}
	if matchedGL != nil {
		nodes = append(nodes, documentFlowNode{
			ID: matchedGL.ID, Stage: stage, ModuleCode: "FI-GL", DocType: "GL",
			DocNo: matchedGL.JournalNo, Status: matchedGL.Status, Date: matchedGL.PostingDate,
			Amount: matchedGL.TotalDebit, Currency: matchedGL.CurrencyCode,
			Route: "/journals", IsCurrent: docType == "GL" && matchIDOrRef(matchedGL.ID, matchedGL.JournalNo, docID, docRef),
		})
	}

	rootRef := httpx.FirstNonEmpty(docRef, docID)
	return documentFlowResponse{
		Flow:     "O2C",
		RootType: docType,
		RootRef:  rootRef,
		Nodes:    nodes,
		Edges:    buildSequentialEdges(nodes),
	}
}

func buildSequentialEdges(nodes []documentFlowNode) []documentFlowEdge {
	if len(nodes) < 2 {
		return []documentFlowEdge{}
	}
	edges := make([]documentFlowEdge, 0, len(nodes)-1)
	for i := 0; i < len(nodes)-1; i++ {
		edges = append(edges, documentFlowEdge{
			From:     nodes[i].DocNo,
			To:       nodes[i+1].DocNo,
			Relation: nodes[i].DocType + "_TO_" + nodes[i+1].DocType,
		})
	}
	return edges
}

func matchIDOrRef(id, docNo, qID, qRef string) bool {
	if qID != "" && strings.EqualFold(strings.TrimSpace(id), strings.TrimSpace(qID)) {
		return true
	}
	if qRef != "" && strings.EqualFold(strings.TrimSpace(docNo), strings.TrimSpace(qRef)) {
		return true
	}
	return false
}

func matchRef(candidate string, targetID, targetNo string) bool {
	c := strings.TrimSpace(candidate)
	if c == "" {
		return false
	}
	return strings.EqualFold(c, strings.TrimSpace(targetID)) || strings.EqualFold(c, strings.TrimSpace(targetNo))
}

func matchContainsRef(candidate string, targetID, targetNo string) bool {
	c := strings.TrimSpace(candidate)
	if c == "" {
		return false
	}
	cl := strings.ToLower(c)
	return (targetID != "" && strings.Contains(cl, strings.ToLower(strings.TrimSpace(targetID)))) ||
		(targetNo != "" && strings.Contains(cl, strings.ToLower(strings.TrimSpace(targetNo))))
}
