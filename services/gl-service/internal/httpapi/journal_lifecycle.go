package httpapi

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) post(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.approve")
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
	// BR-556: exact rational comparison + >=2 lines + positive total.
	tot, err := s.repo.Totals(r.Context(), scope, gldb.JournalEntryTotalsParams{JournalEntryID: e.ID, PostingDate: e.PostingDate})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	dr := platform.NumericToRat(tot.TotalDebit)
	cr := platform.NumericToRat(tot.TotalCredit)
	fDr := platform.NumericToRat(tot.TotalFunctionalDebit)
	fCr := platform.NumericToRat(tot.TotalFunctionalCredit)
	if tot.LineCount < 2 || dr.Sign() <= 0 || dr.Cmp(cr) != 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "total debit tidak sama dengan total kredit",
			httpx.Detail{Field: "lines", Issue: "debit=" + dr.FloatString(4) + ", credit=" + cr.FloatString(4)}))
		return
	}
	if (fDr.Sign() > 0 || fCr.Sign() > 0) && fDr.Cmp(fCr) != 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "total functional debit tidak sama dengan total functional kredit",
			httpx.Detail{Field: "lines", Issue: "functionalDebit=" + fDr.FloatString(4) + ", functionalCredit=" + fCr.FloatString(4)}))
		return
	}

	n, err := s.repo.PostAndEmit(r.Context(), scope, e, rowVer, user)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Draft"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, rowVer+1, entryDTO{
		ID:           id.String(),
		JournalNo:    e.JournalNo,
		PostingDate:  platform.FormatDate(e.PostingDate),
		CurrencyCode: e.CurrencyCode,
		ExchangeRate: formatExchangeRate(e.ExchangeRate),
		TotalDebit:   dr.FloatString(4),
		TotalCredit:  cr.FloatString(4),
		Status:       "Posted",
		RowVersion:   rowVer + 1,
	})
}

func (s *Server) reverse(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "gl.approve")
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
	orig, origLines, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	revRow, n, err := s.repo.ReverseEntryAndEmit(r.Context(), scope, orig, rowVer, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "reversal journal sudah pernah dibuat"))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Posted"))
		return
	}
	revDr := new(big.Rat)
	revCr := new(big.Rat)
	for _, l := range origLines {
		revDr.Add(revDr, platform.NumericToRat(l.CreditAmount))
		revCr.Add(revCr, platform.NumericToRat(l.DebitAmount))
	}
	revNo := "REV-" + orig.JournalNo
	if len(revNo) > 50 {
		revNo = revNo[:50]
	}
	httpx.WriteIDResponse(w, http.StatusCreated, revRow.RowVersion, entryDTO{
		ID:                      revRow.ID.String(),
		JournalNo:               revNo,
		FinancialOrganizationID: orig.FinancialOrganizationID.String(),
		LedgerID:                orig.LedgerID.String(),
		FiscalPeriodID:          orig.FiscalPeriodID.String(),
		PostingDate:             platform.FormatDate(revRow.PostingDate),
		JournalSource:           "Reversal",
		CurrencyCode:            orig.CurrencyCode,
		ExchangeRate:            formatExchangeRate(orig.ExchangeRate),
		TotalDebit:              revDr.FloatString(4),
		TotalCredit:             revCr.FloatString(4),
		SourceDocumentRef:       orig.JournalNo,
		ReversedEntryID:         orig.ID.String(),
		Status:                  revRow.Status,
		RowVersion:              revRow.RowVersion,
	})
}

func (s *Server) trialBalance(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	var ledgerID, periodID uuid.UUID
	var err error
	if v := strings.TrimSpace(r.URL.Query().Get("ledgerId")); v != "" {
		if ledgerID, err = httpx.ParseUUIDParam("ledgerId", v); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("fiscalPeriodId")); v != "" {
		if periodID, err = httpx.ParseUUIDParam("fiscalPeriodId", v); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListAccountBalances(r.Context(), scope, ledgerID, periodID, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]balanceDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, balanceDTO{
			ID:             row.ID.String(),
			LedgerID:       row.LedgerID.String(),
			AccountID:      row.AccountID.String(),
			FiscalPeriodID: row.FiscalPeriodID.String(),
			OpeningBalance: platform.FormatNumeric(row.OpeningBalance, 4),
			PeriodDebit:    platform.FormatNumeric(row.PeriodDebit, 4),
			PeriodCredit:   platform.FormatNumeric(row.PeriodCredit, 4),
			ClosingBalance: platform.FormatNumeric(row.ClosingBalance, 4),
			RowVersion:     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}
