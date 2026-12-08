package httpapi

import (
	"fmt"
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func parseSOMutationBody(req soMutationReq, requireSoNo bool) (
	soNo string,
	customerID uuid.UUID,
	orderDate pgtype.Date,
	currency string,
	totalNum pgtype.Numeric,
	lines []repository.CreateSOLineInput,
	err error,
) {
	soNo = strings.TrimSpace(req.SoNo)
	if requireSoNo && soNo == "" {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("soNo wajib", httpx.Detail{Field: "soNo", Issue: "required"})
	}
	customerID, err = httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, err
	}
	orderDate, err = platform.ParseDate(req.OrderDate)
	if err != nil {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("orderDate harus YYYY-MM-DD", httpx.Detail{Field: "orderDate", Issue: err.Error()})
	}
	currency = strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(currency) != 3 {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("currencyCode harus 3 huruf ISO", httpx.Detail{Field: "currencyCode", Issue: "must be 3-letter ISO code"})
	}
	totalNum, err = platform.ParseNumeric(req.TotalAmount)
	if err != nil {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("totalAmount tidak valid", httpx.Detail{Field: "totalAmount", Issue: err.Error()})
	}
	totRat := platform.NumericToRat(totalNum)
	if totRat == nil || totRat.Sign() <= 0 {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("totalAmount harus > 0", httpx.Detail{Field: "totalAmount", Issue: "must be > 0"})
	}
	if len(req.Lines) == 0 {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("lines minimal 1 baris", httpx.Detail{Field: "lines", Issue: "required"})
	}

	seenLine := make(map[int32]bool, len(req.Lines))
	lines = make([]repository.CreateSOLineInput, 0, len(req.Lines))
	sumRat := new(big.Rat)
	for idx, l := range req.Lines {
		if l.LineNo <= 0 {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("lineNo harus > 0", httpx.Detail{Field: fmt.Sprintf("lines[%d].lineNo", idx), Issue: "must be > 0"})
		}
		if seenLine[l.LineNo] {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("duplikat lineNo pada sales order", httpx.Detail{Field: fmt.Sprintf("lines[%d].lineNo", idx), Issue: "duplicate"})
		}
		seenLine[l.LineNo] = true

		itemID, err := httpx.ParseUUIDParam("lines.itemId", l.ItemID)
		if err != nil {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, err
		}
		qtyNum, err := platform.ParseNumeric(l.OrderQty)
		if err != nil {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("orderQty tidak valid", httpx.Detail{Field: fmt.Sprintf("lines[%d].orderQty", idx), Issue: err.Error()})
		}
		qtyRat := platform.NumericToRat(qtyNum)
		if qtyRat == nil || qtyRat.Sign() <= 0 {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("orderQty harus > 0", httpx.Detail{Field: fmt.Sprintf("lines[%d].orderQty", idx), Issue: "must be > 0"})
		}
		priceNum, err := platform.ParseNumeric(l.UnitPrice)
		if err != nil {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("unitPrice tidak valid", httpx.Detail{Field: fmt.Sprintf("lines[%d].unitPrice", idx), Issue: err.Error()})
		}
		priceRat := platform.NumericToRat(priceNum)
		if priceRat == nil || priceRat.Sign() < 0 {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("unitPrice harus >= 0", httpx.Detail{Field: fmt.Sprintf("lines[%d].unitPrice", idx), Issue: "must be >= 0"})
		}
		grossRat := new(big.Rat).Mul(qtyRat, priceRat)
		discNum, err := platform.ParseOptionalNumeric(httpx.DefaultString(l.DiscountAmount, "0"))
		if err != nil {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("discountAmount tidak valid")
		}
		taxNum, err := platform.ParseOptionalNumeric(httpx.DefaultString(l.TaxAmount, "0"))
		if err != nil {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("taxAmount tidak valid")
		}
		discRat := platform.NumericToRat(discNum)
		taxRat := platform.NumericToRat(taxNum)
		if discRat == nil || discRat.Sign() < 0 || taxRat == nil || taxRat.Sign() < 0 {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("discountAmount dan taxAmount harus >= 0")
		}
		lineNetRat := new(big.Rat).Add(new(big.Rat).Sub(grossRat, discRat), taxRat)
		if strings.TrimSpace(l.NetAmount) != "" {
			netNumParsed, err := platform.ParseNumeric(l.NetAmount)
			if err != nil {
				return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("netAmount tidak valid")
			}
			lineNetRat = platform.NumericToRat(netNumParsed)
		}
		netNum, err := platform.RatToNumeric(lineNetRat, 4)
		if err != nil {
			return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.BadRequest("gagal menghitung netAmount")
		}
		sumRat.Add(sumRat, lineNetRat)
		lines = append(lines, repository.CreateSOLineInput{
			LineNo:         l.LineNo,
			ItemID:         itemID,
			OrderQty:       qtyNum,
			UnitPrice:      priceNum,
			DiscountAmount: discNum,
			TaxAmount:      taxNum,
			NetAmount:      netNum,
		})
	}
	if sumRat.Cmp(totRat) != 0 {
		return "", uuid.Nil, pgtype.Date{}, "", pgtype.Numeric{}, nil, httpx.Unprocessable(
			"TOTAL_MISMATCH",
			fmt.Sprintf("totalAmount %s tidak sama dengan jumlah (orderQty * unitPrice) baris %s", totRat.FloatString(4), sumRat.FloatString(4)),
			httpx.Detail{Field: "totalAmount", Issue: "must equal sum(orderQty * unitPrice)"},
		)
	}
	return soNo, customerID, orderDate, currency, totalNum, lines, nil
}

func (h *Handler) handleCreateSO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req soMutationReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	soNo, custID, orderDate, currency, totalNum, lines, err := parseSOMutationBody(req, true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := h.store.CreateWithLines(r.Context(), scope, repository.CreateSOInput{
		OrganizationID: scope[0],
		SoNo:           soNo,
		CustomerID:     custID,
		OrderDate:      orderDate,
		CurrencyCode:   currency,
		TotalAmount:    totalNum,
		Lines:          lines,
		CorrelationID:  httpx.CorrelationUUID(r),
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, detail.Header.RowVersion, toSalesOrderResp(detail))
}

func (h *Handler) handleListSO(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusFilter *string
	if s := strings.TrimSpace(r.URL.Query().Get("status")); s != "" {
		statusFilter = &s
	}
	rows, total, err := h.store.ListWithCount(r.Context(), scope, statusFilter, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID.String(),
			"organizationId": row.OrganizationID.String(),
			"soNo":           row.SoNo,
			"customerId":     row.CustomerID.String(),
			"orderDate":      platform.FormatDate(row.OrderDate),
			"currencyCode":   row.CurrencyCode,
			"totalAmount":    platform.FormatNumeric(row.TotalAmount, 4),
			"status":            row.Status,
			"creditCheckStatus": row.CreditCheckStatus,
			"rowVersion":        row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleGetSO(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := h.store.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toSalesOrderResp(detail))
}

func (h *Handler) handleUpdateDraftSO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req soMutationReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	_, custID, orderDate, currency, totalNum, lines, err := parseSOMutationBody(req, false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := h.store.UpdateDraftWithLines(r.Context(), scope, repository.UpdateDraftSOInput{
		ID:           id,
		RowVersion:   ver,
		CustomerID:   custID,
		OrderDate:    orderDate,
		CurrencyCode: currency,
		TotalAmount:  totalNum,
		Lines:        lines,
		UpdatedBy:    user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toSalesOrderResp(detail))
}

func (h *Handler) handleDeleteDraftSO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.store.DeleteDraft(r.Context(), scope, id, ver, user); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleConfirmSO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		WarehouseID    string `json:"warehouseId"`
		OverrideCredit bool   `json:"overrideCredit"`
	}
	if err := httpx.DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("overrideCredit")), "true") {
		req.OverrideCredit = true
	}
	var whID *uuid.UUID
	if strings.TrimSpace(req.WarehouseID) != "" {
		parsed, err := httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		whID = &parsed
	}
	detail, err := h.store.ConfirmAndEmitWithCredit(r.Context(), scope, id, ver, whID, req.OverrideCredit, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toSalesOrderResp(detail))
}
