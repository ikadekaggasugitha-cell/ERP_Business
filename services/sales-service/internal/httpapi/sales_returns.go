package httpapi

import (
	"math/big"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleListSalesReturns(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	items, total, err := h.store.ListSalesReturns(r.Context(), scope, st, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleCreateSalesReturn(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req struct {
		RmaNo        string `json:"rmaNo"`
		SalesOrderID string `json:"salesOrderId"`
		CustomerID   string `json:"customerId"`
		ReturnType   string `json:"returnType"`
		Reason       string `json:"reason"`
		TaxInvoiceNo string `json:"taxInvoiceNo"`
		TotalAmount  string `json:"totalAmount"`
		CurrencyCode string `json:"currencyCode"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.RmaNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("rmaNo wajib diisi"))
		return
	}
	custID, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var soPtr *uuid.UUID
	if strings.TrimSpace(req.SalesOrderID) != "" {
		soID, err := httpx.ParseUUIDParam("salesOrderId", req.SalesOrderID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		soPtr = &soID
	}
	rt := strings.TrimSpace(req.ReturnType)
	if rt == "" {
		rt = "RMA"
	}
	if rt != "RMA" && rt != "CreditMemo" && rt != "DebitMemo" {
		httpx.WriteError(w, r, httpx.BadRequest("returnType harus RMA, CreditMemo, atau DebitMemo"))
		return
	}
	amtRaw := strings.TrimSpace(req.TotalAmount)
	if amtRaw == "" {
		amtRaw = "0"
	}
	amtNum, err := platform.ParseNumeric(amtRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("totalAmount tidak valid"))
		return
	}
	if rAmt := platform.NumericToRat(amtNum); rAmt == nil || rAmt.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("totalAmount harus >= 0"))
		return
	}
	curr := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(curr) != 3 {
		curr = "IDR"
	}

	dto, err := h.store.CreateSalesReturn(r.Context(), scope, salesdb.CreateSalesReturnParams{
		OrganizationID: scope[0],
		RmaNo:          strings.TrimSpace(req.RmaNo),
		SalesOrderID:   soPtr,
		CustomerID:     custID,
		ReturnType:     rt,
		Reason:         strings.TrimSpace(req.Reason),
		TaxInvoiceNo:   trimOptStr(req.TaxInvoiceNo),
		TotalAmount:    amtNum,
		CurrencyCode:   curr,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleApproveSalesReturn(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cur, err := h.store.GetSalesReturn(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if cur.CreatedBy != "" && cur.CreatedBy == actor.String() && !httpx.HasRole(r.Context(), "SYSTEM_ADMIN") {
		httpx.WriteError(w, r, &httpx.APIError{
			Status:  http.StatusForbidden,
			Code:    "SOD_VIOLATION",
			Message: "pembuat RMA/Memo tidak boleh menyetujui dokumennya sendiri",
		})
		return
	}
	dto, err := h.store.TransitionSalesReturn(r.Context(), scope, id, "Draft", "Approved", actor)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleCompleteSalesReturn(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.TransitionSalesReturn(r.Context(), scope, id, "Approved", "Completed", actor)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleAatpCheck(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	var req struct {
		AvailableStock      map[string]string `json:"availableStock,omitempty"`
		DefaultAvailableQty string            `json:"defaultAvailableQty,omitempty"`
	}
	if r.ContentLength > 0 {
		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	var defaultAvailRat *big.Rat
	if strings.TrimSpace(req.DefaultAvailableQty) != "" {
		n, err := platform.ParseNumeric(req.DefaultAvailableQty)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("defaultAvailableQty tidak valid"))
			return
		}
		defaultAvailRat = platform.NumericToRat(n)
	}

	pool := make(map[string]*big.Rat, len(req.AvailableStock))
	for itemID, rawQty := range req.AvailableStock {
		n, err := platform.ParseNumeric(rawQty)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("availableStock tidak valid"))
			return
		}
		rVal := platform.NumericToRat(n)
		if rVal == nil || rVal.Sign() < 0 {
			rVal = new(big.Rat)
		}
		pool[itemID] = new(big.Rat).Set(rVal)
	}

	orders, _, err := h.store.ListWithCount(r.Context(), scope, nil, 200, 0)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	openOrders := make([]salesdb.ListSalesOrdersRow, 0, len(orders))
	for _, o := range orders {
		if o.Status == "Confirmed" || o.Status == "Draft" {
			openOrders = append(openOrders, o)
		}
	}
	// Confirmed priority over Draft, earliest orderDate first
	sort.Slice(openOrders, func(i, j int) bool {
		if openOrders[i].Status != openOrders[j].Status {
			return openOrders[i].Status == "Confirmed"
		}
		return platform.FormatDate(openOrders[i].OrderDate) < platform.FormatDate(openOrders[j].OrderDate)
	})

	results := make([]map[string]any, 0, len(openOrders))
	backorderOrders := 0
	for _, o := range openOrders {
		detail, err := h.store.GetByID(r.Context(), scope, o.ID)
		if err != nil {
			continue
		}
		reqTotal := new(big.Rat)
		allocTotal := new(big.Rat)
		backTotal := new(big.Rat)
		for _, line := range detail.Lines {
			ordQty := platform.NumericToRat(line.OrderQty)
			delQty := platform.NumericToRat(line.DeliveredQty)
			if ordQty == nil {
				ordQty = new(big.Rat)
			}
			if delQty == nil {
				delQty = new(big.Rat)
			}
			need := new(big.Rat).Sub(ordQty, delQty)
			if need.Sign() <= 0 {
				continue
			}
			reqTotal.Add(reqTotal, need)

			itemKey := line.ItemID.String()
			avail, ok := pool[itemKey]
			if !ok {
				if defaultAvailRat != nil && defaultAvailRat.Sign() > 0 {
					avail = new(big.Rat).Set(defaultAvailRat)
				} else {
					avail = new(big.Rat)
				}
				pool[itemKey] = avail
			}
			alloc := new(big.Rat).Set(need)
			if avail.Cmp(need) < 0 {
				alloc = new(big.Rat).Set(avail)
			}
			avail.Sub(avail, alloc)
			back := new(big.Rat).Sub(need, alloc)
			allocTotal.Add(allocTotal, alloc)
			backTotal.Add(backTotal, back)
		}
		if reqTotal.Sign() <= 0 {
			continue
		}
		status := "FullATP"
		if allocTotal.Sign() == 0 {
			status = "Backorder"
			backorderOrders++
		} else if backTotal.Sign() > 0 {
			status = "PartialATP"
			backorderOrders++
		}
		results = append(results, map[string]any{
			"salesOrderId":  o.ID.String(),
			"soNo":          o.SoNo,
			"orderDate":     platform.FormatDate(o.OrderDate),
			"orderStatus":   o.Status,
			"atpStatus":     status,
			"requestedQty":  reqTotal.FloatString(4),
			"allocatedQty":  allocTotal.FloatString(4),
			"backorderQty":  backTotal.FloatString(4),
		})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"evaluatedOrders": len(results),
		"backorderOrders": backorderOrders,
		"data":            results,
	})
}
