package httpapi

import (
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type salesQuotationReq struct {
	QuotationNo   string      `json:"quotationNo"`
	CustomerID    string      `json:"customerId"`
	QuotationDate string      `json:"quotationDate,omitempty"`
	ValidUntil    string      `json:"validUntil,omitempty"`
	CurrencyCode  string      `json:"currencyCode,omitempty"`
	Lines         []soLineReq `json:"lines"`
}

func (h *Handler) handleListQuotations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		statusPtr = &raw
	}

	items, total, err := h.store.ListQuotationsWithCount(r.Context(), scope, statusPtr, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleCreateQuotation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req salesQuotationReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	qNo := strings.TrimSpace(req.QuotationNo)
	if qNo == "" || len(req.Lines) == 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quotationNo dan minimal 1 line wajib diisi"))
		return
	}
	custID, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.QuotationDate) != "" {
		d, err := platform.ParseDate(req.QuotationDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("quotationDate harus YYYY-MM-DD"))
			return
		}
		qDate = d
	}
	var validUntil pgtype.Date
	if strings.TrimSpace(req.ValidUntil) != "" {
		d, err := platform.ParseDate(req.ValidUntil)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("validUntil harus YYYY-MM-DD"))
			return
		}
		validUntil = d
	}
	ccy := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(ccy) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 karakter ISO-4217"))
		return
	}

	totRat := new(big.Rat)
	qLines := make([]repository.CreateQuotationLineInput, 0, len(req.Lines))
	for i, l := range req.Lines {
		itemID, err := httpx.ParseUUIDParam(fmt.Sprintf("lines[%d].itemId", i), l.ItemID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		qNum, err := platform.ParseNumeric(l.OrderQty)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest(fmt.Sprintf("lines[%d].orderQty tidak valid", i)))
			return
		}
		pNum, err := platform.ParseNumeric(l.UnitPrice)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest(fmt.Sprintf("lines[%d].unitPrice tidak valid", i)))
			return
		}
		qRat := platform.NumericToRat(qNum)
		pRat := platform.NumericToRat(pNum)
		if qRat == nil || qRat.Sign() <= 0 || pRat == nil || pRat.Sign() < 0 {
			httpx.WriteError(w, r, httpx.BadRequest(fmt.Sprintf("lines[%d] qty harus > 0 dan unitPrice >= 0", i)))
			return
		}
		lineNo := l.LineNo
		if lineNo <= 0 {
			lineNo = int32(i + 1)
		}
		totRat.Add(totRat, new(big.Rat).Mul(qRat, pRat))
		qLines = append(qLines, repository.CreateQuotationLineInput{
			LineNo:    lineNo,
			ItemID:    itemID,
			OrderQty:  qNum,
			UnitPrice: pNum,
		})
	}
	totNum, _ := platform.RatToNumeric(totRat, 4)

	dto, err := h.store.CreateQuotation(r.Context(), scope, repository.CreateQuotationInput{
		OrganizationID: scope[0],
		QuotationNo:    qNo,
		CustomerID:     custID,
		QuotationDate:  qDate,
		ValidUntil:     validUntil,
		CurrencyCode:   ccy,
		TotalAmount:    totNum,
		Lines:          qLines,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleConvertQuotationToOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	qID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		SoNo      string `json:"soNo,omitempty"`
		OrderDate string `json:"orderDate,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	orderDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.OrderDate) != "" {
		if orderDate, err = platform.ParseDate(req.OrderDate); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("orderDate harus YYYY-MM-DD"))
			return
		}
	}

	q, soDetail, err := h.store.ConvertQuotationToOrder(
		r.Context(), scope, qID, strings.TrimSpace(req.SoNo), orderDate, user, httpx.CorrelationUUID(r),
	)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, soDetail.Header.RowVersion, map[string]any{
		"quotation":  q,
		"salesOrder": toSalesOrderResp(soDetail),
	})
}

func (h *Handler) handleReturnSO(w http.ResponseWriter, r *http.Request) {
	scope, _, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	soID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		ReturnNo string `json:"returnNo,omitempty"`
		Reason   string `json:"reason"`
		Lines    []struct {
			ItemID    string `json:"itemId"`
			ReturnQty string `json:"returnQty"`
		} `json:"lines"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if len(req.Lines) == 0 {
		httpx.WriteError(w, r, httpx.BadRequest("lines wajib diisi minimal 1 item retur"))
		return
	}
	detail, err := h.store.GetByID(r.Context(), scope, soID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if detail.Header.Status != "Confirmed" && detail.Header.Status != "Delivered" {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_SO_STATUS", "retur hanya diperbolehkan untuk sales order Confirmed atau Delivered"))
		return
	}

	type lineInfo struct {
		maxQty *big.Rat
		price  *big.Rat
	}
	byItem := make(map[uuid.UUID]lineInfo, len(detail.Lines))
	for _, l := range detail.Lines {
		maxQ := platform.NumericToRat(l.OrderQty)
		if dq := platform.NumericToRat(l.DeliveredQty); dq != nil && dq.Sign() > 0 {
			maxQ = dq
		}
		byItem[l.ItemID] = lineInfo{maxQty: maxQ, price: platform.NumericToRat(l.UnitPrice)}
	}

	creditTotal := new(big.Rat)
	retLines := make([]map[string]any, 0, len(req.Lines))
	for i, rl := range req.Lines {
		itemID, err := httpx.ParseUUIDParam(fmt.Sprintf("lines[%d].itemId", i), rl.ItemID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		info, ok := byItem[itemID]
		if !ok {
			httpx.WriteError(w, r, httpx.Unprocessable("ITEM_NOT_IN_ORDER", "item retur tidak ditemukan pada sales order"))
			return
		}
		qNum, err := platform.ParseNumeric(rl.ReturnQty)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest(fmt.Sprintf("lines[%d].returnQty tidak valid", i)))
			return
		}
		qRat := platform.NumericToRat(qNum)
		if qRat == nil || qRat.Sign() <= 0 || qRat.Cmp(info.maxQty) > 0 {
			httpx.WriteError(w, r, httpx.Unprocessable("RETURN_QTY_EXCEEDED", "returnQty harus > 0 dan <= qty sales order"))
			return
		}
		lineAmt := new(big.Rat).Mul(qRat, info.price)
		creditTotal.Add(creditTotal, lineAmt)
		amtNum, _ := platform.RatToNumeric(lineAmt, 4)
		retLines = append(retLines, map[string]any{
			"itemId":     itemID.String(),
			"returnQty":  platform.FormatNumeric(qNum, 4),
			"lineCredit": platform.FormatNumeric(amtNum, 4),
		})
	}

	retNo := httpx.DefaultString(req.ReturnNo, "SR-"+detail.Header.SoNo)
	totCreditNum, _ := platform.RatToNumeric(creditTotal, 4)
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, detail.Header.RowVersion, map[string]any{
		"salesOrderId":     detail.Header.ID.String(),
		"soNo":             detail.Header.SoNo,
		"returnNo":         retNo,
		"reason":           strings.TrimSpace(req.Reason),
		"currencyCode":     detail.Header.CurrencyCode,
		"creditMemoAmount": platform.FormatNumeric(totCreditNum, 4),
		"creditMemoStatus": "Pending",
		"lines":            retLines,
	})
}
