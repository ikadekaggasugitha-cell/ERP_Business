package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.create")
	if !ok {
		return
	}

	var req createReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.JournalNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("journalNo wajib diisi"))
		return
	}
	pd, err := platform.ParseDate(req.PostingDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("postingDate harus YYYY-MM-DD"))
		return
	}
	finOrg, e1 := uuid.Parse(req.FinancialOrganizationID)
	ledger, e2 := uuid.Parse(req.LedgerID)
	period, e3 := uuid.Parse(req.FiscalPeriodID)
	if e1 != nil || e2 != nil || e3 != nil {
		httpx.WriteError(w, r, httpx.BadRequest("financialOrganizationId/ledgerId/fiscalPeriodId harus UUID"))
		return
	}
	exRate, err := platform.ParseOptionalNumeric(httpx.DefaultString(req.ExchangeRate, "1"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("exchangeRate bukan angka desimal valid"))
		return
	}
	if rVal := platform.NumericToRat(exRate); rVal == nil || rVal.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("exchangeRate harus > 0"))
		return
	}
	lines, err := buildLineParams(scope[0], user, exRate, req.Lines)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var srcRef *string
	if v := strings.TrimSpace(req.SourceDocumentRef); v != "" {
		srcRef = &v
	}

	entry := gldb.CreateJournalEntryParams{
		OrganizationID:          scope[0],
		JournalNo:               strings.TrimSpace(req.JournalNo),
		FinancialOrganizationID: finOrg,
		LedgerID:                ledger,
		FiscalPeriodID:          period,
		PostingDate:             pd,
		JournalSource:           httpx.DefaultString(req.JournalSource, "Manual"),
		SourceDocumentRef:       srcRef,
		CurrencyCode:            strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR")),
		ExchangeRate:            exRate,
		CorrelationID:           httpx.CorrelationUUID(r),
		CreatedBy:               user,
	}

	created, err := s.repo.CreateEntryWithLines(r.Context(), scope, entry, lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "journalNo sudah ada di tahun fiskal ini"))
		return
	}
	totDr, totCr := sumLineParams(lines)
	dto := entryDTO{
		ID:                      created.ID.String(),
		JournalNo:               entry.JournalNo,
		FinancialOrganizationID: entry.FinancialOrganizationID.String(),
		LedgerID:                entry.LedgerID.String(),
		FiscalPeriodID:          entry.FiscalPeriodID.String(),
		PostingDate:             platform.FormatDate(created.PostingDate),
		JournalSource:           entry.JournalSource,
		CurrencyCode:            entry.CurrencyCode,
		ExchangeRate:            formatExchangeRate(entry.ExchangeRate),
		TotalDebit:              totDr,
		TotalCredit:             totCr,
		Status:                  created.Status,
		RowVersion:              created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	e, lines, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lineDTOs := make([]lineDTO, 0, len(lines))
	for _, l := range lines {
		desc := ""
		if l.Description != nil {
			desc = *l.Description
		}
		lineDTOs = append(lineDTOs, lineDTO{
			ID:                l.ID.String(),
			LineNo:            l.LineNo,
			AccountID:         l.AccountID.String(),
			DebitAmount:       platform.FormatNumeric(l.DebitAmount, 4),
			CreditAmount:      platform.FormatNumeric(l.CreditAmount, 4),
			FunctionalAmount:  platform.FormatNumeric(l.FunctionalAmount, 4),
			CostCenterID:      optUUIDStr(l.CostCenterID),
			ProfitCenterID:    optUUIDStr(l.ProfitCenterID),
			BusinessPartnerID: optUUIDStr(l.BusinessPartnerID),
			Description:       desc,
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, e.RowVersion, toEntryDTO(e, lineDTOs))
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, gldb.ListJournalEntriesParams{Limit: limit, Offset: offset})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]entryDTO, 0, len(rows))
	for _, e := range rows {
		src := ""
		if e.SourceDocumentRef != nil {
			src = *e.SourceDocumentRef
		}
		rev := ""
		if e.ReversedEntryID != nil {
			rev = e.ReversedEntryID.String()
		}
		out = append(out, entryDTO{
			ID:                      e.ID.String(),
			JournalNo:               e.JournalNo,
			FinancialOrganizationID: e.FinancialOrganizationID.String(),
			LedgerID:                e.LedgerID.String(),
			FiscalPeriodID:          e.FiscalPeriodID.String(),
			PostingDate:             platform.FormatDate(e.PostingDate),
			JournalSource:           e.JournalSource,
			CurrencyCode:            e.CurrencyCode,
			ExchangeRate:            formatExchangeRate(e.ExchangeRate),
			TotalDebit:              platform.FormatNumeric(e.TotalDebit, 4),
			TotalCredit:             platform.FormatNumeric(e.TotalCredit, 4),
			SourceDocumentRef:       src,
			ReversedEntryID:         rev,
			Status:                  e.Status,
			RowVersion:              e.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.update")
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
	e, _, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	exRate := e.ExchangeRate
	rateChanged := false
	if strings.TrimSpace(req.ExchangeRate) != "" {
		exRate, err = platform.ParseOptionalNumeric(req.ExchangeRate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("exchangeRate bukan angka desimal valid"))
			return
		}
		if rVal := platform.NumericToRat(exRate); rVal == nil || rVal.Sign() <= 0 {
			httpx.WriteError(w, r, httpx.BadRequest("exchangeRate harus > 0"))
			return
		}
		rateChanged = true
	}
	var lines []gldb.CreateJournalLineParams
	if len(req.Lines) > 0 {
		if rateChanged {
			for i := range req.Lines {
				req.Lines[i].FunctionalAmount = ""
			}
		}
		lines, err = buildLineParams(e.OrganizationID, user, exRate, req.Lines)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	srcRef := e.SourceDocumentRef
	if v := strings.TrimSpace(req.SourceDocumentRef); v != "" {
		srcRef = &v
	}
	curr := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, e.CurrencyCode))
	n, err := s.repo.UpdateDraftEntry(r.Context(), scope, gldb.UpdateJournalEntryDraftParams{
		ID:                e.ID,
		PostingDate:       e.PostingDate,
		CurrencyCode:      curr,
		ExchangeRate:      exRate,
		SourceDocumentRef: srcRef,
		UpdatedBy:         &user,
		RowVersion:        rowVer,
	}, lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Draft"))
		return
	}
	updated, updatedLines, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lineDTOs := make([]lineDTO, 0, len(updatedLines))
	for _, l := range updatedLines {
		lineDTOs = append(lineDTOs, lineDTO{
			ID:               l.ID.String(),
			LineNo:           l.LineNo,
			AccountID:        l.AccountID.String(),
			DebitAmount:      platform.FormatNumeric(l.DebitAmount, 4),
			CreditAmount:     platform.FormatNumeric(l.CreditAmount, 4),
			FunctionalAmount: platform.FormatNumeric(l.FunctionalAmount, 4),
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion, toEntryDTO(updated, lineDTOs))
}

func (s *Server) deleteDraft(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.update")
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
	e, _, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	n, err := s.repo.SoftDeleteDraft(r.Context(), scope, gldb.SoftDeleteJournalEntryParams{
		ID:          e.ID,
		PostingDate: e.PostingDate,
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
