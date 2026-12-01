package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/tax-service/internal/taxdb"
)

func (s *Server) createCode(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "tax:write")
	if !ok {
		return
	}
	var req taxCodeReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.TaxType) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan taxType wajib diisi"))
		return
	}
	rateNum, err := platform.ParseNumeric(req.Rate)
	if err != nil || platform.NumericToRat(rateNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("rate tidak valid"))
		return
	}
	var glPtr *uuid.UUID
	if strings.TrimSpace(req.GLAccountID) != "" {
		gl, err := httpx.ParseUUIDParam("glAccountId", req.GLAccountID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		glPtr = &gl
	}
	created, err := s.repo.CreateTaxCode(r.Context(), scope, taxdb.CreateTaxCodeParams{
		OrganizationID: scope[0],
		Code:           strings.TrimSpace(req.Code),
		Rate:           rateNum,
		TaxType:        strings.TrimSpace(req.TaxType),
		GlAccountID:    glPtr,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode pajak sudah dipakai"))
		return
	}
	dto := taxCodeDTO{
		ID:         created.ID.String(),
		Code:       strings.TrimSpace(req.Code),
		Rate:       platform.FormatNumeric(rateNum, 4),
		TaxType:    strings.TrimSpace(req.TaxType),
		RowVersion: created.RowVersion,
	}
	if glPtr != nil {
		dto.GLAccountID = glPtr.String()
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) listCodes(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "tax:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListTaxCodesWithCount(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]taxCodeDTO, 0, len(rows))
	for _, c := range rows {
		dto := taxCodeDTO{
			ID:         c.ID.String(),
			Code:       c.Code,
			Rate:       platform.FormatNumeric(c.Rate, 4),
			TaxType:    c.TaxType,
			RowVersion: c.RowVersion,
		}
		if c.GlAccountID != nil {
			dto.GLAccountID = c.GlAccountID.String()
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createTxn(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "tax:write")
	if !ok {
		return
	}
	var req taxInvoiceReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.SourceDocumentRef) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("sourceDocumentRef wajib diisi"))
		return
	}
	codeID, err := httpx.ParseUUIDParam("taxCodeId", req.TaxCodeID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	baseNum, err := platform.ParseNumeric(req.BaseAmount)
	if err != nil || platform.NumericToRat(baseNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("baseAmount tidak valid"))
		return
	}

	var taxNum pgtype.Numeric
	if strings.TrimSpace(req.TaxAmount) == "" {
		tc, err := s.repo.GetTaxCode(r.Context(), scope, codeID)
		if err != nil {
			httpx.WriteError(w, r, httpx.MapDBError(err, ""))
			return
		}
		taxNum, err = computeTaxFromRate(baseNum, tc.Rate)
		if err != nil {
			httpx.WriteError(w, r, httpx.Internal("tax calculation failed"))
			return
		}
	} else {
		taxNum, err = platform.ParseNumeric(req.TaxAmount)
		if err != nil || platform.NumericToRat(taxNum).Sign() < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("taxAmount tidak valid"))
			return
		}
	}

	var efaktur *string
	if e := strings.TrimSpace(req.EfakturNo); e != "" {
		efaktur = &e
	}
	draft := "Draft"
	txn := taxdb.CreateTaxTransactionParams{
		OrganizationID:    scope[0],
		SourceDocumentRef: strings.TrimSpace(req.SourceDocumentRef),
		TaxCodeID:         codeID,
		BaseAmount:        baseNum,
		TaxAmount:         taxNum,
		EfakturNo:         efaktur,
		EfakturStatus:     &draft,
		CreatedBy:         user,
	}
	baseStr := platform.FormatNumeric(baseNum, 4)
	taxStr := platform.FormatNumeric(taxNum, 4)
	payload, _ := json.Marshal(map[string]any{
		"sourceDocumentRef": txn.SourceDocumentRef,
		"taxCodeId":         codeID.String(),
		"efakturNo":         strings.TrimSpace(req.EfakturNo),
		"baseAmount":        baseStr,
		"taxAmount":         taxStr,
		"status":            "Draft",
	})
	ev := taxdb.InsertOutboxParams{
		AggregateType:  "TaxTransaction",
		EventType:      "tax.invoice.issued",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreateTransactionAndEmit(r.Context(), scope, txn, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "dokumen pajak duplikat"))
		return
	}
	dto := taxInvoiceDTO{
		ID:                created.ID.String(),
		TaxCodeID:         codeID.String(),
		SourceDocumentRef: txn.SourceDocumentRef,
		BaseAmount:        baseStr,
		TaxAmount:         taxStr,
		EfakturNo:         strings.TrimSpace(req.EfakturNo),
		EfakturStatus:     draft,
		RowVersion:        created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) getTxn(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "tax:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	t, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, t.RowVersion, taxInvoiceDTO{
		ID:                t.ID.String(),
		TaxCodeID:         t.TaxCodeID.String(),
		SourceDocumentRef: t.SourceDocumentRef,
		BaseAmount:        platform.FormatNumeric(t.BaseAmount, 4),
		TaxAmount:         platform.FormatNumeric(t.TaxAmount, 4),
		EfakturNo:         deref(t.EfakturNo),
		EfakturStatus:     deref(t.EfakturStatus),
		RowVersion:        t.RowVersion,
	})
}

func (s *Server) listTxn(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "tax:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	statusFilter := strings.TrimSpace(r.URL.Query().Get("efakturStatus"))
	rows, total, err := s.repo.ListTxnWithCount(r.Context(), scope, statusFilter, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]taxInvoiceDTO, 0, len(rows))
	for _, t := range rows {
		out = append(out, taxInvoiceDTO{
			ID:                t.ID.String(),
			TaxCodeID:         t.TaxCodeID.String(),
			SourceDocumentRef: t.SourceDocumentRef,
			BaseAmount:        platform.FormatNumeric(t.BaseAmount, 4),
			TaxAmount:         platform.FormatNumeric(t.TaxAmount, 4),
			EfakturNo:         deref(t.EfakturNo),
			EfakturStatus:     deref(t.EfakturStatus),
			RowVersion:        t.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) reportEfaktur(w http.ResponseWriter, r *http.Request) {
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
	if err := requireTaxApprove(r); err != nil {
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
	var req reportReq
	if err := httpx.DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	t, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if t.CreatedBy != uuid.Nil && t.CreatedBy == user && !httpx.HasRole(r.Context(), "SYSTEM_ADMIN") {
		httpx.WriteError(w, r, httpx.Forbidden("maker-checker separation of duties: creator cannot report own tax invoice"))
		return
	}
	if strings.EqualFold(deref(t.EfakturStatus), "Reported") {
		httpx.WriteError(w, r, httpx.Conflict("ALREADY_REPORTED", "faktur pajak sudah pernah dilaporkan"))
		return
	}
	efakturNo := httpx.DefaultString(req.EfakturNo, deref(t.EfakturNo))
	if efakturNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("efakturNo wajib diisi untuk pelaporan e-Faktur"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"sourceDocumentRef": t.SourceDocumentRef,
		"efakturNo":         efakturNo,
		"ntte":              strings.TrimSpace(req.NTTE),
		"baseAmount":        platform.FormatNumeric(t.BaseAmount, 4),
		"taxAmount":         platform.FormatNumeric(t.TaxAmount, 4),
		"efakturStatus":     "Reported",
	})
	newVer, err := s.repo.ReportEfakturAndEmit(r.Context(), scope, taxdb.ReportTaxTransactionParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
		EfakturNo:  strings.TrimSpace(req.EfakturNo),
	}, taxdb.InsertOutboxParams{
		AggregateType:  "TaxTransaction",
		AggregateID:    id,
		EventType:      "tax.efaktur.reported",
		Payload:        payload,
		OrganizationID: t.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, taxInvoiceDTO{
		ID:                t.ID.String(),
		TaxCodeID:         t.TaxCodeID.String(),
		SourceDocumentRef: t.SourceDocumentRef,
		BaseAmount:        platform.FormatNumeric(t.BaseAmount, 4),
		TaxAmount:         platform.FormatNumeric(t.TaxAmount, 4),
		EfakturNo:         efakturNo,
		EfakturStatus:     "Reported",
		RowVersion:        newVer,
	})
}

func computeTaxFromRate(base, ratePct pgtype.Numeric) (pgtype.Numeric, error) {
	b := platform.NumericToRat(base)
	r := platform.NumericToRat(ratePct)
	hundred := big.NewRat(100, 1)
	tax := new(big.Rat).Mul(b, r)
	tax.Quo(tax, hundred)
	return platform.RatToNumeric(tax, 4)
}
