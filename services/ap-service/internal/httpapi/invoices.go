package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/apdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
	if !ok {
		return
	}
	var req createReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	invDate, err := platform.ParseDate(req.InvoiceDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invoiceDate harus YYYY-MM-DD", httpx.Detail{Field: "invoiceDate", Issue: err.Error()}))
		return
	}
	dueDate, err := platform.ParseDate(req.DueDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("dueDate harus YYYY-MM-DD", httpx.Detail{Field: "dueDate", Issue: err.Error()}))
		return
	}
	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.InvoiceNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("invoiceNo wajib diisi", httpx.Detail{Field: "invoiceNo", Issue: "required"}))
		return
	}
	total, lines, err := validateTotalAndLines(scope[0], user, req.TotalAmount, req.Lines)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rate, err := parseExchangeRate(req.ExchangeRate)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var grRef *string
	if strings.TrimSpace(req.GoodsReceiptRef) != "" {
		g := strings.TrimSpace(req.GoodsReceiptRef)
		grRef = &g
	}
	var poRef *string
	if strings.TrimSpace(req.PurchaseOrderRef) != "" {
		p := strings.TrimSpace(req.PurchaseOrderRef)
		poRef = &p
	}
	entry := apdb.CreateInvoiceParams{
		OrganizationID:    scope[0],
		InvoiceNo:         strings.TrimSpace(req.InvoiceNo),
		VendorID:          vendorID,
		InvoiceDate:       invDate,
		DueDate:           dueDate,
		CurrencyCode:      httpx.DefaultString(req.CurrencyCode, "IDR"),
		ExchangeRate:      rate,
		TotalAmount:       total,
		OutstandingAmount: total,
		GoodsReceiptRef:   grRef,
		PurchaseOrderRef:  poRef,
		CreatedBy:         user,
	}
	created, err := s.repo.CreateInvoiceWithLines(r.Context(), scope, entry, lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor dokumen sudah dipakai"))
		return
	}
	dto := invoiceDTO{
		ID:               created.ID.String(),
		InvoiceNo:        entry.InvoiceNo,
		VendorID:         vendorID.String(),
		InvoiceDate:      platform.FormatDate(created.InvoiceDate),
		DueDate:          platform.FormatDate(dueDate),
		CurrencyCode:     httpx.DefaultString(req.CurrencyCode, "IDR"),
		ExchangeRate:     platform.FormatNumeric(rate, 8),
		TotalAmount:      platform.FormatNumeric(total, 4),
		GoodsReceiptRef:  grRef,
		PurchaseOrderRef: poRef,
		Status:           created.Status,
		RowVersion:       created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ap:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	inv, lines, err := s.repo.GetWithLines(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lineDTOs := make([]lineDTO, 0, len(lines))
	for _, l := range lines {
		lineDTOs = append(lineDTOs, lineDTO{
			ID:          l.ID.String(),
			LineNo:      l.LineNo,
			AccountID:   l.AccountID.String(),
			Amount:      platform.FormatNumeric(l.Amount, 4),
			Description: l.Description,
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, inv.RowVersion, invoiceDTO{
		ID:                inv.ID.String(),
		InvoiceNo:         inv.InvoiceNo,
		VendorID:          inv.VendorID.String(),
		InvoiceDate:       platform.FormatDate(inv.InvoiceDate),
		DueDate:           platform.FormatDate(inv.DueDate),
		CurrencyCode:      inv.CurrencyCode,
		ExchangeRate:      platform.FormatNumeric(inv.ExchangeRate, 8),
		TotalAmount:       platform.FormatNumeric(inv.TotalAmount, 4),
		OutstandingAmount: platform.FormatNumeric(inv.OutstandingAmount, 4),
		GoodsReceiptRef:   inv.GoodsReceiptRef,
		PurchaseOrderRef:  inv.PurchaseOrderRef,
		GlJournalRef:      inv.GlJournalRef,
		Status:            inv.Status,
		RowVersion:        inv.RowVersion,
		Lines:             lineDTOs,
	})
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ap:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, statusFilter, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]invoiceDTO, 0, len(rows))
	for _, inv := range rows {
		out = append(out, invoiceDTO{
			ID:                inv.ID.String(),
			InvoiceNo:         inv.InvoiceNo,
			VendorID:          inv.VendorID.String(),
			InvoiceDate:       platform.FormatDate(inv.InvoiceDate),
			DueDate:           platform.FormatDate(inv.DueDate),
			CurrencyCode:      inv.CurrencyCode,
			ExchangeRate:      platform.FormatNumeric(inv.ExchangeRate, 8),
			TotalAmount:       platform.FormatNumeric(inv.TotalAmount, 4),
			OutstandingAmount: platform.FormatNumeric(inv.OutstandingAmount, 4),
			GoodsReceiptRef:   inv.GoodsReceiptRef,
			PurchaseOrderRef:  inv.PurchaseOrderRef,
			GlJournalRef:      inv.GlJournalRef,
			Status:            inv.Status,
			RowVersion:        inv.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req updateReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dueDate, err := platform.ParseDate(req.DueDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("dueDate harus YYYY-MM-DD"))
		return
	}
	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	inv, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if inv.Status != "Draft" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya vendor invoice berstatus Draft yang dapat diubah"))
		return
	}
	if dueDate.Time.Before(inv.InvoiceDate.Time) {
		httpx.WriteError(w, r, httpx.BadRequest("dueDate tidak boleh lebih awal dari invoiceDate"))
		return
	}
	currency := strings.ToUpper(strings.TrimSpace(httpx.DefaultString(req.CurrencyCode, inv.CurrencyCode)))
	if len(currency) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf ISO"))
		return
	}
	total, lines, err := validateTotalAndLines(inv.OrganizationID, user, req.TotalAmount, req.Lines)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rateRaw := strings.TrimSpace(req.ExchangeRate)
	var rate pgtype.Numeric
	if rateRaw == "" {
		rate = inv.ExchangeRate
	} else if rate, err = parseExchangeRate(rateRaw); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var grRef *string
	if strings.TrimSpace(req.GoodsReceiptRef) != "" {
		g := strings.TrimSpace(req.GoodsReceiptRef)
		grRef = &g
	}
	newVer, err := s.repo.UpdateDraftWithLines(r.Context(), scope, apdb.UpdateDraftInvoiceParams{
		ID:              inv.ID,
		InvoiceDate:     inv.InvoiceDate,
		RowVersion:      rowVer,
		VendorID:        vendorID,
		DueDate:         dueDate,
		CurrencyCode:    currency,
		ExchangeRate:    rate,
		TotalAmount:     total,
		GoodsReceiptRef: grRef,
		UpdatedBy:       &user,
	}, lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, invoiceDTO{
		ID:           inv.ID.String(),
		InvoiceNo:    inv.InvoiceNo,
		VendorID:     vendorID.String(),
		InvoiceDate:  platform.FormatDate(inv.InvoiceDate),
		DueDate:      platform.FormatDate(dueDate),
		CurrencyCode: currency,
		ExchangeRate: platform.FormatNumeric(rate, 8),
		TotalAmount:  platform.FormatNumeric(total, 4),
		Status:       inv.Status,
		RowVersion:   newVer,
	})
}

func (s *Server) deleteDraft(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	inv, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	n, err := s.repo.DeleteDraft(r.Context(), scope, apdb.DeleteDraftInvoiceParams{
		ID:          inv.ID,
		InvoiceDate: inv.InvoiceDate,
		RowVersion:  rowVer,
		UpdatedBy:   &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Draft"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) record(w http.ResponseWriter, r *http.Request) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := requireAPApprove(r); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	inv, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if inv.CreatedBy != uuid.Nil && inv.CreatedBy == user && !httpx.HasRole(r.Context(), "SYSTEM_ADMIN") {
		httpx.WriteError(w, r, httpx.Forbidden("maker-checker separation of duties: creator cannot approve own invoice"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"invoiceId":        inv.ID.String(),
		"invoiceNo":        inv.InvoiceNo,
		"vendorId":         inv.VendorID.String(),
		"invoiceDate":      platform.FormatDate(inv.InvoiceDate),
		"dueDate":          platform.FormatDate(inv.DueDate),
		"currencyCode":     inv.CurrencyCode,
		"exchangeRate":     platform.FormatNumeric(inv.ExchangeRate, 8),
		"totalAmount":      platform.FormatNumeric(inv.TotalAmount, 4),
		"goodsReceiptRef":  inv.GoodsReceiptRef,
		"purchaseOrderRef": inv.PurchaseOrderRef,
		"status":           "Recorded",
	})
	ev := apdb.InsertOutboxParams{
		AggregateType:  "APInvoice",
		AggregateID:    inv.ID,
		EventType:      "ap.invoice.recorded",
		Payload:        payload,
		OrganizationID: inv.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	n, err := s.repo.RecordAndEmit(r.Context(), scope,
		apdb.RecordInvoiceParams{ID: id, InvoiceDate: inv.InvoiceDate, RowVersion: rowVer, UpdatedBy: &user}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Draft"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, rowVer+1, invoiceDTO{
		ID:           id.String(),
		InvoiceNo:    inv.InvoiceNo,
		VendorID:     inv.VendorID.String(),
		InvoiceDate:  platform.FormatDate(inv.InvoiceDate),
		DueDate:      platform.FormatDate(inv.DueDate),
		CurrencyCode: inv.CurrencyCode,
		ExchangeRate: platform.FormatNumeric(inv.ExchangeRate, 8),
		TotalAmount:  platform.FormatNumeric(inv.TotalAmount, 4),
		Status:       "Recorded",
		RowVersion:   rowVer + 1,
	})
}

func parseExchangeRate(raw string) (pgtype.Numeric, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = "1"
	}
	n, err := platform.ParseNumeric(s)
	if err != nil {
		return pgtype.Numeric{}, httpx.BadRequest("exchangeRate tidak valid", httpx.Detail{Field: "exchangeRate", Issue: err.Error()})
	}
	if r := platform.NumericToRat(n); r == nil || r.Sign() <= 0 {
		return pgtype.Numeric{}, httpx.BadRequest("exchangeRate harus > 0", httpx.Detail{Field: "exchangeRate", Issue: "must be positive"})
	}
	return n, nil
}

func validateTotalAndLines(orgID, user uuid.UUID, totalRaw string, reqLines []lineReq) (pgtype.Numeric, []apdb.CreateInvoiceLineParams, error) {
	totalNum, err := platform.ParseNumeric(totalRaw)
	if err != nil {
		return pgtype.Numeric{}, nil, httpx.BadRequest("totalAmount tidak valid", httpx.Detail{Field: "totalAmount", Issue: err.Error()})
	}
	totalRat := platform.NumericToRat(totalNum)
	if totalRat.Sign() <= 0 {
		return pgtype.Numeric{}, nil, httpx.BadRequest("totalAmount harus > 0", httpx.Detail{Field: "totalAmount", Issue: "must be positive"})
	}

	lineSum := new(big.Rat)
	lines := make([]apdb.CreateInvoiceLineParams, 0, len(reqLines))
	for _, l := range reqLines {
		acct, err := httpx.ParseUUIDParam("lines[].accountId", l.AccountID)
		if err != nil {
			return pgtype.Numeric{}, nil, err
		}
		amtNum, err := platform.ParseNumeric(l.Amount)
		if err != nil {
			return pgtype.Numeric{}, nil, httpx.BadRequest("lines[].amount tidak valid", httpx.Detail{Field: "lines[].amount", Issue: err.Error()})
		}
		amtRat := platform.NumericToRat(amtNum)
		if amtRat.Sign() < 0 {
			return pgtype.Numeric{}, nil, httpx.BadRequest("lines[].amount tidak boleh negatif")
		}
		lineSum.Add(lineSum, amtRat)

		var itemPtr *uuid.UUID
		if strings.TrimSpace(l.ItemID) != "" {
			u, err := httpx.ParseUUIDParam("lines[].itemId", l.ItemID)
			if err != nil {
				return pgtype.Numeric{}, nil, err
			}
			itemPtr = &u
		}
		var qty, unitPrice pgtype.Numeric
		if strings.TrimSpace(l.Quantity) != "" {
			qty, err = platform.ParseNumeric(l.Quantity)
			if err != nil {
				return pgtype.Numeric{}, nil, httpx.BadRequest("lines[].quantity tidak valid")
			}
		}
		if strings.TrimSpace(l.UnitPrice) != "" {
			unitPrice, err = platform.ParseNumeric(l.UnitPrice)
			if err != nil {
				return pgtype.Numeric{}, nil, httpx.BadRequest("lines[].unitPrice tidak valid")
			}
		}
		var desc *string
		if d := strings.TrimSpace(l.Description); d != "" {
			desc = &d
		}
		lines = append(lines, apdb.CreateInvoiceLineParams{
			OrganizationID: orgID,
			LineNo:         l.LineNo,
			AccountID:      acct,
			ItemID:         itemPtr,
			Quantity:       qty,
			UnitPrice:      unitPrice,
			Amount:         amtNum,
			Description:    desc,
			CreatedBy:      user,
		})
	}
	if len(lines) > 0 && lineSum.Cmp(totalRat) != 0 {
		return pgtype.Numeric{}, nil, httpx.Unprocessable("AMOUNT_MISMATCH", "jumlah lines[].amount harus sama dengan totalAmount")
	}
	return totalNum, lines, nil
}
