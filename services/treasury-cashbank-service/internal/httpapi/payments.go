package httpapi

import (
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type allocReq struct {
	TargetDocumentRef string `json:"targetDocumentRef"`
	InvoiceID         string `json:"invoiceId,omitempty"`
	InvoiceType       string `json:"invoiceType,omitempty"`
	AllocatedAmount   string `json:"allocatedAmount"`
	DiscountAmount    string `json:"discountAmount,omitempty"`
}

type paymentReq struct {
	OrganizationID uuid.UUID  `json:"organizationId"`
	PaymentNo      string     `json:"paymentNo"`
	PaymentType    string     `json:"paymentType"`
	BankAccountID  uuid.UUID  `json:"bankAccountId"`
	PartyID        *uuid.UUID `json:"partyId"`
	Amount         string     `json:"amount"`
	ExchangeRate   string     `json:"exchangeRate,omitempty"`
	PaymentDate    string     `json:"paymentDate"`
	ExternalRef    *string    `json:"externalRef"`
	GlJournalRef   *string    `json:"glJournalRef,omitempty"`
	Allocations    []allocReq `json:"allocations"`
}

func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	var req paymentReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	org, err := pickOrg(req.OrganizationID, scope)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	payAmt, _, payDate, rate, allocParams, err := validatePaymentFields(req, true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.CreatePayment(r.Context(), scope, treasurydb.CreatePaymentParams{
		OrganizationID: org,
		PaymentNo:      strings.TrimSpace(req.PaymentNo),
		PaymentType:    req.PaymentType,
		BankAccountID:  req.BankAccountID,
		PartyID:        req.PartyID,
		Amount:         payAmt,
		ExchangeRate:   rate,
		PaymentDate:    payDate,
		ExternalRef:    req.ExternalRef,
		GlJournalRef:   req.GlJournalRef,
		CorrelationID:  httpx.CorrelationUUID(r),
		CreatedBy:      actor,
	}, allocParams)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("rekening bank tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor pembayaran sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, map[string]any{
		"id":           res.ID,
		"paymentNo":    strings.TrimSpace(req.PaymentNo),
		"exchangeRate": platform.FormatNumeric(rate, 8),
		"glJournalRef": req.GlJournalRef,
		"status":       res.Status,
		"rowVersion":   res.RowVersion,
	})
}

func (s *Server) listPayments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		statusPtr = &st
	}
	var bankIDPtr *uuid.UUID
	if rawBank := strings.TrimSpace(r.URL.Query().Get("bankAccountId")); rawBank != "" {
		bid, err := httpx.ParseUUIDParam("bankAccountId", rawBank)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		bankIDPtr = &bid
	}
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, treasurydb.ListPaymentsParams{
		Limit:         limit,
		Offset:        offset,
		Status:        statusPtr,
		BankAccountID: bankIDPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, map[string]any{
			"id":             p.ID,
			"organizationId": p.OrganizationID,
			"paymentNo":      p.PaymentNo,
			"paymentType":    p.PaymentType,
			"bankAccountId":  p.BankAccountID,
			"partyId":        p.PartyID,
			"amount":         platform.FormatNumeric(p.Amount, 4),
			"exchangeRate":   platform.FormatNumeric(p.ExchangeRate, 8),
			"paymentDate":    platform.FormatDate(p.PaymentDate),
			"status":         p.Status,
			"externalRef":    p.ExternalRef,
			"glJournalRef":   p.GlJournalRef,
			"rowVersion":     p.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, allocs, err := s.repo.GetWithAllocations(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("pembayaran tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	allocOut := make([]map[string]any, 0, len(allocs))
	for _, a := range allocs {
		allocOut = append(allocOut, map[string]any{
			"id":                a.ID,
			"targetDocumentRef": a.TargetDocumentRef,
			"allocatedAmount":   platform.FormatNumeric(a.AllocatedAmount, 4),
			"discountAmount":    platform.FormatNumeric(a.DiscountAmount, 4),
			"rowVersion":        a.RowVersion,
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, p.RowVersion, map[string]any{
		"id":             p.ID,
		"organizationId": p.OrganizationID,
		"paymentNo":      p.PaymentNo,
		"paymentType":    p.PaymentType,
		"bankAccountId":  p.BankAccountID,
		"partyId":        p.PartyID,
		"amount":         platform.FormatNumeric(p.Amount, 4),
		"exchangeRate":   platform.FormatNumeric(p.ExchangeRate, 8),
		"paymentDate":    platform.FormatDate(p.PaymentDate),
		"status":         p.Status,
		"externalRef":    p.ExternalRef,
		"glJournalRef":   p.GlJournalRef,
		"correlationId":  p.CorrelationID,
		"rowVersion":     p.RowVersion,
		"allocations":    allocOut,
	})
}

func (s *Server) updateDraftPayment(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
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
	var req paymentReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	payAmt, payRat, payDate, rate, allocParams, err := validatePaymentFields(req, false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, existingAllocs, err := s.repo.GetWithAllocations(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("pembayaran tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.Status != "Draft" || existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "pembayaran bukan Draft atau versi bentrok"))
		return
	}
	if strings.TrimSpace(req.ExchangeRate) == "" && existing.ExchangeRate.Valid {
		rate = existing.ExchangeRate
	}
	var updatedAllocs []treasurydb.CreatePaymentAllocationParams
	if req.Allocations != nil {
		updatedAllocs = allocParams
	} else if len(existingAllocs) > 0 {
		existingSum := new(big.Rat)
		for _, a := range existingAllocs {
			if rVal := platform.NumericToRat(a.AllocatedAmount); rVal != nil {
				existingSum.Add(existingSum, rVal)
			}
		}
		if existingSum.Cmp(payRat) > 0 {
			httpx.WriteError(w, r, httpx.BadRequest("total alokasi yang ada melebihi amount pembayaran baru"))
			return
		}
	}
	newVer, err := s.repo.UpdateDraft(r.Context(), scope, treasurydb.UpdateDraftPaymentParams{
		ID:            id,
		RowVersion:    ver,
		PaymentType:   req.PaymentType,
		BankAccountID: req.BankAccountID,
		PartyID:       req.PartyID,
		Amount:        payAmt,
		ExchangeRate:  rate,
		PaymentDate:   payDate,
		ExternalRef:   req.ExternalRef,
		UpdatedBy:     &actor,
	}, updatedAllocs)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "pembayaran berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":           id,
		"exchangeRate": platform.FormatNumeric(rate, 8),
		"status":       "Draft",
		"rowVersion":   newVer,
	})
}

func (s *Server) deleteDraftPayment(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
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
	existing, _, err := s.repo.GetWithAllocations(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("pembayaran tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.Status != "Draft" || existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "hanya pembayaran Draft dengan versi cocok yang dapat dihapus"))
		return
	}
	n, err := s.repo.DeleteDraft(r.Context(), scope, treasurydb.DeleteDraftPaymentParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "pembayaran berubah secara bersamaan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validatePaymentFields(req paymentReq, requireNo bool) (pgtype.Numeric, *big.Rat, pgtype.Date, pgtype.Numeric, []treasurydb.CreatePaymentAllocationParams, error) {
	if requireNo && strings.TrimSpace(req.PaymentNo) == "" {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("paymentNo wajib diisi")
	}
	if req.PaymentType != "Outgoing" && req.PaymentType != "Incoming" {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("paymentType harus Outgoing atau Incoming")
	}
	if req.BankAccountID == uuid.Nil {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("bankAccountId wajib diisi")
	}
	amt, err := platform.ParseNumeric(req.Amount)
	if err != nil {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("amount tidak valid")
	}
	payRat := platform.NumericToRat(amt)
	if payRat == nil || payRat.Sign() <= 0 {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("amount harus > 0")
	}
	rateRaw := strings.TrimSpace(req.ExchangeRate)
	if rateRaw == "" {
		rateRaw = "1"
	}
	rate, err := platform.ParseNumeric(rateRaw)
	if err != nil {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("exchangeRate tidak valid")
	}
	if rateRat := platform.NumericToRat(rate); rateRat == nil || rateRat.Sign() <= 0 {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("exchangeRate harus > 0")
	}
	payDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.PaymentDate) != "" {
		d, err := platform.ParseDate(req.PaymentDate)
		if err != nil {
			return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("paymentDate harus YYYY-MM-DD")
		}
		payDate = d
	}
	allocParams := make([]treasurydb.CreatePaymentAllocationParams, 0, len(req.Allocations))
	allocTotal := new(big.Rat)
	for _, a := range req.Allocations {
		targetRef := httpx.DefaultString(a.TargetDocumentRef, strings.TrimSpace(a.InvoiceID))
		if targetRef == "" {
			return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("targetDocumentRef alokasi wajib diisi")
		}
		aNum, err := platform.ParseNumeric(a.AllocatedAmount)
		if err != nil {
			return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("allocatedAmount tidak valid")
		}
		aRat := platform.NumericToRat(aNum)
		if aRat == nil || aRat.Sign() <= 0 {
			return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("allocatedAmount harus > 0")
		}
		discNum, err := platform.ParseOptionalNumeric(a.DiscountAmount)
		if err != nil {
			return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("discountAmount tidak valid")
		}
		if dRat := platform.NumericToRat(discNum); dRat == nil || dRat.Sign() < 0 {
			return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("discountAmount tidak boleh negatif")
		}
		allocTotal.Add(allocTotal, aRat)
		allocParams = append(allocParams, treasurydb.CreatePaymentAllocationParams{
			TargetDocumentRef: targetRef,
			AllocatedAmount:   aNum,
			DiscountAmount:    discNum,
		})
	}
	if allocTotal.Cmp(payRat) > 0 {
		return pgtype.Numeric{}, nil, pgtype.Date{}, pgtype.Numeric{}, nil, httpx.BadRequest("total alokasi melebihi amount pembayaran")
	}
	return amt, payRat, payDate, rate, allocParams, nil
}
