package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type rfqCreateReq struct {
	RfqNo                 string `json:"rfqNo"`
	PurchaseRequisitionID string `json:"purchaseRequisitionId,omitempty"`
	Title                 string `json:"title"`
	DeadlineDate          string `json:"deadlineDate,omitempty"`
}

type rfqQuoteReq struct {
	VendorID        string `json:"vendorId"`
	ItemID          string `json:"itemId"`
	QuotedQty       string `json:"quotedQty"`
	QuotedUnitPrice string `json:"quotedUnitPrice"`
	LeadTimeDays    int32  `json:"leadTimeDays"`
	Notes           string `json:"notes,omitempty"`
}

type rfqAwardReq struct {
	VendorID     string   `json:"vendorId"`
	PoNo         string   `json:"poNo,omitempty"`
	CurrencyCode string   `json:"currencyCode,omitempty"`
	OrderDate    string   `json:"orderDate,omitempty"`
	QuoteIDs     []string `json:"quoteIds,omitempty"`
}

type rfqQuoteDTO struct {
	ID              string `json:"id"`
	VendorID        string `json:"vendorId"`
	ItemID          string `json:"itemId"`
	QuotedQty       string `json:"quotedQty"`
	QuotedUnitPrice string `json:"quotedUnitPrice"`
	LeadTimeDays    int32  `json:"leadTimeDays"`
	Notes           string `json:"notes,omitempty"`
	IsWinner        bool   `json:"isWinner"`
	RowVersion      int32  `json:"rowVersion"`
}

type rfqDTO struct {
	ID                    string        `json:"id"`
	RfqNo                 string        `json:"rfqNo,omitempty"`
	PurchaseRequisitionID string        `json:"purchaseRequisitionId,omitempty"`
	Title                 string        `json:"title,omitempty"`
	DeadlineDate          string        `json:"deadlineDate,omitempty"`
	Status                string        `json:"status"`
	AwardedVendorID       string        `json:"awardedVendorId,omitempty"`
	AwardedPoID           string        `json:"awardedPoId,omitempty"`
	AwardedPoNo           string        `json:"awardedPoNo,omitempty"`
	RowVersion            int32         `json:"rowVersion"`
	Quotes                []rfqQuoteDTO `json:"quotes,omitempty"`
}

func (s *Server) createRFQ(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	var req rfqCreateReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.RfqNo) == "" || strings.TrimSpace(req.Title) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("rfqNo dan title wajib diisi"))
		return
	}
	var prID *uuid.UUID
	if strings.TrimSpace(req.PurchaseRequisitionID) != "" {
		parsed, err := httpx.ParseUUIDParam("purchaseRequisitionId", req.PurchaseRequisitionID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		prID = &parsed
	}
	var deadline pgtype.Date
	if strings.TrimSpace(req.DeadlineDate) != "" {
		parsed, err := platform.ParseDate(req.DeadlineDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("deadlineDate harus YYYY-MM-DD"))
			return
		}
		deadline = parsed
	}
	row, err := s.repo.CreateRFQ(r.Context(), scope, procurementdb.CreateRFQParams{
		OrganizationID:        scope[0],
		RfqNo:                 strings.TrimSpace(req.RfqNo),
		PurchaseRequisitionID: prID,
		Title:                 strings.TrimSpace(req.Title),
		DeadlineDate:          deadline,
		CreatedBy:             user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, row.RowVersion, rfqDTO{
		ID:         row.ID.String(),
		RfqNo:      strings.TrimSpace(req.RfqNo),
		Title:      strings.TrimSpace(req.Title),
		Status:     row.Status,
		RowVersion: row.RowVersion,
	})
}

func (s *Server) listRFQs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	rows, total, err := s.repo.ListRFQsWithCount(r.Context(), scope, procurementdb.ListRFQsParams{
		Limit:  limit,
		Offset: offset,
		Status: st,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]rfqDTO, 0, len(rows))
	for _, row := range rows {
		item := rfqDTO{
			ID:           row.ID.String(),
			RfqNo:        row.RfqNo,
			Title:        row.Title,
			DeadlineDate: platform.FormatDate(row.DeadlineDate),
			Status:       row.Status,
			RowVersion:   row.RowVersion,
		}
		if row.PurchaseRequisitionID != nil {
			item.PurchaseRequisitionID = row.PurchaseRequisitionID.String()
		}
		if row.AwardedVendorID != nil {
			item.AwardedVendorID = row.AwardedVendorID.String()
		}
		if row.AwardedPoID != nil {
			item.AwardedPoID = row.AwardedPoID.String()
		}
		out = append(out, item)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getRFQ(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetRFQDetail(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("rfq tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	quotes := make([]rfqQuoteDTO, 0, len(detail.Quotes))
	for _, q := range detail.Quotes {
		dto := rfqQuoteDTO{
			ID:              q.ID.String(),
			VendorID:        q.VendorID.String(),
			ItemID:          q.ItemID.String(),
			QuotedQty:       platform.FormatNumeric(q.QuotedQty, 4),
			QuotedUnitPrice: platform.FormatNumeric(q.QuotedUnitPrice, 4),
			LeadTimeDays:    q.LeadTimeDays,
			IsWinner:        q.IsWinner,
			RowVersion:      q.RowVersion,
		}
		if q.Notes != nil {
			dto.Notes = *q.Notes
		}
		quotes = append(quotes, dto)
	}
	dto := rfqDTO{
		ID:           detail.Header.ID.String(),
		RfqNo:        detail.Header.RfqNo,
		Title:        detail.Header.Title,
		DeadlineDate: platform.FormatDate(detail.Header.DeadlineDate),
		Status:       detail.Header.Status,
		RowVersion:   detail.Header.RowVersion,
		Quotes:       quotes,
	}
	if detail.Header.PurchaseRequisitionID != nil {
		dto.PurchaseRequisitionID = detail.Header.PurchaseRequisitionID.String()
	}
	if detail.Header.AwardedVendorID != nil {
		dto.AwardedVendorID = detail.Header.AwardedVendorID.String()
	}
	if detail.Header.AwardedPoID != nil {
		dto.AwardedPoID = detail.Header.AwardedPoID.String()
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, dto)
}

func (s *Server) addRFQQuote(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	rfqID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req rfqQuoteReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qtyNum, err := platform.ParseNumeric(req.QuotedQty)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("quotedQty tidak valid"))
		return
	}
	if qRat := platform.NumericToRat(qtyNum); qRat == nil || qRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quotedQty harus > 0"))
		return
	}
	priceNum, err := platform.ParseNumeric(req.QuotedUnitPrice)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("quotedUnitPrice tidak valid"))
		return
	}
	if pRat := platform.NumericToRat(priceNum); pRat == nil || pRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quotedUnitPrice tidak boleh negatif"))
		return
	}
	if req.LeadTimeDays < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("leadTimeDays tidak boleh negatif"))
		return
	}
	var notes *string
	if t := strings.TrimSpace(req.Notes); t != "" {
		notes = &t
	}
	row, err := s.repo.AddRFQQuote(r.Context(), scope, procurementdb.CreateRFQQuoteParams{
		OrganizationID:  scope[0],
		RfqID:           rfqID,
		VendorID:        vendorID,
		ItemID:          itemID,
		QuotedQty:       qtyNum,
		QuotedUnitPrice: priceNum,
		LeadTimeDays:    req.LeadTimeDays,
		Notes:           notes,
		CreatedBy:       user,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("rfq tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrRFQNotOpen) {
			httpx.WriteError(w, r, httpx.Conflict("RFQ_CLOSED", "rfq sudah ditutup atau di-award"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusCreated, row.RowVersion, rfqQuoteDTO{
		ID:              row.ID.String(),
		VendorID:        vendorID.String(),
		ItemID:          itemID.String(),
		QuotedQty:       platform.FormatNumeric(qtyNum, 4),
		QuotedUnitPrice: platform.FormatNumeric(priceNum, 4),
		LeadTimeDays:    req.LeadTimeDays,
		IsWinner:        row.IsWinner,
		RowVersion:      row.RowVersion,
	})
}

func (s *Server) awardRFQ(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	rfqID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req rfqAwardReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	orderDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.OrderDate) != "" {
		parsed, err := platform.ParseDate(req.OrderDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("orderDate harus YYYY-MM-DD"))
			return
		}
		orderDate = parsed
	}
	currency := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if currency == "" {
		currency = "IDR"
	}
	if len(currency) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus ISO 3 huruf"))
		return
	}
	quoteIDs := make([]uuid.UUID, 0, len(req.QuoteIDs))
	for _, rawID := range req.QuoteIDs {
		qid, err := httpx.ParseUUIDParam("quoteIds[]", rawID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		quoteIDs = append(quoteIDs, qid)
	}
	res, err := s.repo.AwardRFQAndCreatePO(
		r.Context(),
		scope,
		rfqID,
		vendorID,
		user,
		strings.TrimSpace(req.PoNo),
		currency,
		orderDate,
		quoteIDs,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("rfq tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrRFQNotOpen) {
			httpx.WriteError(w, r, httpx.Conflict("RFQ_ALREADY_AWARDED", "rfq tidak dalam status Open"))
			return
		}
		if errors.Is(err, repository.ErrNoQuotesForVendor) {
			httpx.WriteError(w, r, httpx.BadRequest("vendor belum memiliki quote pada RFQ ini"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, rfqDTO{
		ID:              res.RFQID.String(),
		Status:          res.Status,
		AwardedVendorID: vendorID.String(),
		AwardedPoID:     res.POID.String(),
		AwardedPoNo:     res.PoNo,
		RowVersion:      res.RowVersion,
	})
}
