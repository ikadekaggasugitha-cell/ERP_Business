package httpapi

import (
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) createPO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	var req poUpsertReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.PoNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("poNo wajib diisi"))
		return
	}
	vendor, prID, orderDate, currency, rate, totalNum, lines, err := validatePOInput(scope[0], user, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	po := procurementdb.CreatePurchaseOrderParams{
		OrganizationID:        scope[0],
		PoNo:                  strings.TrimSpace(req.PoNo),
		VendorID:              vendor,
		PurchaseRequisitionID: prID,
		OrderDate:             orderDate,
		CurrencyCode:          currency,
		ExchangeRate:          rate,
		TotalAmount:           totalNum,
		CreatedBy:             user,
	}
	created, err := s.repo.CreateWithLines(r.Context(), scope, po, lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor PO sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, poDTO{
		ID:           created.ID.String(),
		PoNo:         po.PoNo,
		VendorID:     vendor.String(),
		OrderDate:    platform.FormatDate(orderDate),
		CurrencyCode: currency,
		ExchangeRate: platform.FormatNumeric(rate, 8),
		TotalAmount:  platform.FormatNumeric(totalNum, 4),
		Status:       created.Status,
		RowVersion:   created.RowVersion,
	})
}

func (s *Server) listPOs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusFilter *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		statusFilter = &st
	}
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, procurementdb.ListPurchaseOrdersParams{
		Limit:  limit,
		Offset: offset,
		Status: statusFilter,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]poDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, poDTO{
			ID:           row.ID.String(),
			PoNo:         row.PoNo,
			VendorID:     row.VendorID.String(),
			OrderDate:    platform.FormatDate(row.OrderDate),
			CurrencyCode: row.CurrencyCode,
			ExchangeRate: platform.FormatNumeric(row.ExchangeRate, 8),
			TotalAmount:  platform.FormatNumeric(row.TotalAmount, 4),
			Status:       row.Status,
			RowVersion:   row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getPO(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lines := make([]poLineDTO, 0, len(detail.Lines))
	for _, l := range detail.Lines {
		lines = append(lines, poLineDTO{
			ID:          l.ID.String(),
			LineNo:      l.LineNo,
			ItemID:      l.ItemID.String(),
			OrderQty:    platform.FormatNumeric(l.OrderQty, 4),
			ReceivedQty: platform.FormatNumeric(l.ReceivedQty, 4),
			UnitPrice:   platform.FormatNumeric(l.UnitPrice, 4),
		})
	}
	dto := poDTO{
		ID:           detail.Header.ID.String(),
		PoNo:         detail.Header.PoNo,
		VendorID:     detail.Header.VendorID.String(),
		OrderDate:    platform.FormatDate(detail.Header.OrderDate),
		CurrencyCode: detail.Header.CurrencyCode,
		ExchangeRate: platform.FormatNumeric(detail.Header.ExchangeRate, 8),
		TotalAmount:  platform.FormatNumeric(detail.Header.TotalAmount, 4),
		Status:       detail.Header.Status,
		RowVersion:   detail.Header.RowVersion,
		Lines:        lines,
	}
	if detail.Header.PurchaseRequisitionID != nil {
		dto.PurchaseRequisitionID = detail.Header.PurchaseRequisitionID.String()
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, dto)
}

func (s *Server) updatePO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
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
	var req poUpsertReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	vendor, prID, orderDate, currency, rate, totalNum, lines, err := validatePOInput(scope[0], user, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	newVer, n, err := s.repo.UpdateDraftWithLines(r.Context(), scope, procurementdb.UpdateDraftPurchaseOrderParams{
		ID:                    id,
		RowVersion:            rowVer,
		VendorID:              vendor,
		PurchaseRequisitionID: prID,
		OrderDate:             orderDate,
		CurrencyCode:          currency,
		ExchangeRate:          rate,
		TotalAmount:           totalNum,
		UpdatedBy:             &user,
	}, lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Draft"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, poDTO{
		ID:           id.String(),
		VendorID:     vendor.String(),
		OrderDate:    platform.FormatDate(orderDate),
		CurrencyCode: currency,
		ExchangeRate: platform.FormatNumeric(rate, 8),
		TotalAmount:  platform.FormatNumeric(totalNum, 4),
		Status:       "Draft",
		RowVersion:   newVer,
	})
}

func (s *Server) deletePO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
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
	n, err := s.repo.DeleteDraft(r.Context(), scope, procurementdb.SoftDeleteDraftPurchaseOrderParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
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

func (s *Server) approvePO(w http.ResponseWriter, r *http.Request) {
	if !httpx.HasPermission(r.Context(), "procurement:approve") && !httpx.HasPermission(r.Context(), "procurement.approve") {
		httpx.WriteError(w, r, httpx.Forbidden("izin procurement:approve dibutuhkan"))
		return
	}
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
	var body struct {
		AccountID    string `json:"accountId,omitempty"`
		CostCenterID string `json:"costCenterId,omitempty"`
		FiscalYear   int32  `json:"fiscalYear,omitempty"`
	}
	if err := httpx.DecodeOptionalJSON(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if detail.Header.CreatedBy != uuid.Nil && user == detail.Header.CreatedBy && !httpx.HasRole(r.Context(), "SYSTEM_ADMIN") {
		httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusForbidden, Code: "SOD_VIOLATION", Message: "pembuat purchase order tidak boleh menyetujui PO sendiri"})
		return
	}
	fy := body.FiscalYear
	if fy <= 0 {
		if detail.Header.OrderDate.Valid {
			fy = int32(detail.Header.OrderDate.Time.Year())
		} else {
			fy = int32(time.Now().UTC().Year())
		}
	}
	evMap := map[string]any{
		"poNo":         detail.Header.PoNo,
		"vendorId":     detail.Header.VendorID.String(),
		"currencyCode": detail.Header.CurrencyCode,
		"totalAmount":  platform.FormatNumeric(detail.Header.TotalAmount, 4),
		"fiscalYear":   fy,
		"status":       "Approved",
	}
	if acc := strings.TrimSpace(body.AccountID); acc != "" {
		if _, err := httpx.ParseUUIDParam("accountId", acc); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		evMap["accountId"] = acc
	}
	if cc := strings.TrimSpace(body.CostCenterID); cc != "" {
		if _, err := httpx.ParseUUIDParam("costCenterId", cc); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		evMap["costCenterId"] = cc
	}
	payload, _ := json.Marshal(evMap)
	ev := procurementdb.InsertOutboxParams{
		AggregateType:  "PurchaseOrder",
		AggregateID:    detail.Header.ID,
		EventType:      "procurement.po.approved",
		Payload:        payload,
		OrganizationID: detail.Header.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	newVer, n, err := s.repo.ApproveAndEmit(r.Context(), scope, procurementdb.ApprovePurchaseOrderParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Draft"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, poDTO{
		ID:         id.String(),
		PoNo:       detail.Header.PoNo,
		Status:     "Approved",
		RowVersion: newVer,
	})
}

func validatePOInput(orgID, user uuid.UUID, req poUpsertReq) (uuid.UUID, *uuid.UUID, pgtype.Date, string, pgtype.Numeric, pgtype.Numeric, []procurementdb.CreatePurchaseOrderLineParams, error) {
	zero := pgtype.Numeric{}
	bad := func(err error) (uuid.UUID, *uuid.UUID, pgtype.Date, string, pgtype.Numeric, pgtype.Numeric, []procurementdb.CreatePurchaseOrderLineParams, error) {
		return uuid.Nil, nil, pgtype.Date{}, "", zero, zero, nil, err
	}
	vendor, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		return bad(err)
	}
	var prID *uuid.UUID
	if strings.TrimSpace(req.PurchaseRequisitionID) != "" {
		parsed, err := httpx.ParseUUIDParam("purchaseRequisitionId", req.PurchaseRequisitionID)
		if err != nil {
			return bad(err)
		}
		prID = &parsed
	}
	orderDate, err := platform.ParseDate(req.OrderDate)
	if err != nil {
		return bad(httpx.BadRequest("orderDate harus YYYY-MM-DD"))
	}
	currency := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(currency) != 3 {
		return bad(httpx.BadRequest("currencyCode harus 3 karakter ISO"))
	}
	rateRaw := strings.TrimSpace(req.ExchangeRate)
	if rateRaw == "" {
		rateRaw = "1"
	}
	rateNum, err := platform.ParseNumeric(rateRaw)
	if err != nil {
		return bad(httpx.BadRequest("exchangeRate tidak valid"))
	}
	if rateRat := platform.NumericToRat(rateNum); rateRat == nil || rateRat.Sign() <= 0 {
		return bad(httpx.BadRequest("exchangeRate harus > 0"))
	}
	totalNum, err := platform.ParseNumeric(req.TotalAmount)
	if err != nil {
		return bad(httpx.BadRequest("totalAmount tidak valid"))
	}
	totalRat := platform.NumericToRat(totalNum)
	if totalRat == nil || totalRat.Sign() <= 0 {
		return bad(httpx.BadRequest("totalAmount harus > 0"))
	}
	if len(req.Lines) == 0 {
		return bad(httpx.BadRequest("minimal satu PO line wajib diisi"))
	}

	lines := make([]procurementdb.CreatePurchaseOrderLineParams, 0, len(req.Lines))
	seenLine := make(map[int32]bool, len(req.Lines))
	lineSum := new(big.Rat)
	for _, l := range req.Lines {
		if l.LineNo <= 0 || seenLine[l.LineNo] {
			return bad(httpx.BadRequest("lines[].lineNo harus > 0 dan unik"))
		}
		seenLine[l.LineNo] = true
		itemID, err := httpx.ParseUUIDParam("lines[].itemId", l.ItemID)
		if err != nil {
			return bad(err)
		}
		qtyNum, err := platform.ParseNumeric(l.OrderQty)
		if err != nil {
			return bad(httpx.BadRequest("lines[].orderQty tidak valid"))
		}
		qtyRat := platform.NumericToRat(qtyNum)
		if qtyRat == nil || qtyRat.Sign() <= 0 {
			return bad(httpx.BadRequest("lines[].orderQty harus > 0"))
		}
		priceNum, err := platform.ParseNumeric(l.UnitPrice)
		if err != nil {
			return bad(httpx.BadRequest("lines[].unitPrice tidak valid"))
		}
		priceRat := platform.NumericToRat(priceNum)
		if priceRat == nil || priceRat.Sign() < 0 {
			return bad(httpx.BadRequest("lines[].unitPrice harus >= 0"))
		}
		lineSum.Add(lineSum, new(big.Rat).Mul(qtyRat, priceRat))
		lines = append(lines, procurementdb.CreatePurchaseOrderLineParams{
			OrganizationID: orgID,
			LineNo:         l.LineNo,
			ItemID:         itemID,
			OrderQty:       qtyNum,
			UnitPrice:      priceNum,
			CreatedBy:      user,
		})
	}
	if lineSum.Cmp(totalRat) != 0 {
		return bad(&httpx.APIError{
			Status:  http.StatusUnprocessableEntity,
			Code:    "TOTAL_MISMATCH",
			Message: "totalAmount harus sama dengan jumlah (orderQty * unitPrice)",
		})
	}
	return vendor, prID, orderDate, currency, rateNum, totalNum, lines, nil
}
