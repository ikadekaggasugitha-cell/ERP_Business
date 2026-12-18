package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func checkFiscalPeriodOpen(ctx context.Context, q *gldb.Queries, orgID, periodID uuid.UUID) error {
	if periodID == uuid.Nil {
		return nil
	}
	st, err := q.GetFiscalPeriodStatus(ctx, gldb.GetFiscalPeriodStatusParams{
		OrganizationID: orgID,
		PeriodID:       periodID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	if strings.EqualFold(strings.TrimSpace(st), "Closed") || strings.EqualFold(strings.TrimSpace(st), "Locked") {
		return httpx.Unprocessable("FISCAL_PERIOD_CLOSED", "fiscal period is closed or locked")
	}
	return nil
}

// ConsumePeriodStatus idempotently records a fiscal period status transition in gl.fiscal_period_status.
func (r *JournalRepository) ConsumePeriodStatus(
	ctx context.Context,
	scope []uuid.UUID,
	mark gldb.MarkEventProcessedParams,
	up gldb.UpsertFiscalPeriodStatusParams,
) (bool, error) {
	var applied bool
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		n, err := q.MarkEventProcessed(ctx, mark)
		if err != nil || n == 0 {
			return err
		}
		if err := q.UpsertFiscalPeriodStatus(ctx, up); err != nil {
			return err
		}
		applied = true
		return nil
	})
	return applied, err
}

// PostAndEmit atomically verifies fiscal period status + BR-556 balance, transitions Draft->Posted,
// accumulates gl.account_balance in functional currency, and appends the enriched gl.journal.posted outbox event.
func (r *JournalRepository) PostAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	entry gldb.GlJournalEntry,
	rowVer int32,
	actor uuid.UUID,
) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		if err := checkFiscalPeriodOpen(ctx, q, entry.OrganizationID, entry.FiscalPeriodID); err != nil {
			return err
		}
		tot, err := q.JournalEntryTotals(ctx, gldb.JournalEntryTotalsParams{
			JournalEntryID: entry.ID,
			PostingDate:    entry.PostingDate,
		})
		if err != nil {
			return err
		}
		dr := platform.NumericToRat(tot.TotalDebit)
		cr := platform.NumericToRat(tot.TotalCredit)
		fDr := platform.NumericToRat(tot.TotalFunctionalDebit)
		fCr := platform.NumericToRat(tot.TotalFunctionalCredit)
		if tot.LineCount < 2 || dr.Sign() <= 0 || dr.Cmp(cr) != 0 {
			return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "total debit tidak sama dengan total kredit",
				httpx.Detail{Field: "lines", Issue: "debit=" + dr.FloatString(4) + ", credit=" + cr.FloatString(4)})
		}
		if (fDr.Sign() > 0 || fCr.Sign() > 0) && fDr.Cmp(fCr) != 0 {
			return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "total functional debit tidak sama dengan total functional kredit",
				httpx.Detail{Field: "lines", Issue: "functionalDebit=" + fDr.FloatString(4) + ", functionalCredit=" + fCr.FloatString(4)})
		}
		n, err = q.PostJournalEntry(ctx, gldb.PostJournalEntryParams{
			ID:          entry.ID,
			PostingDate: entry.PostingDate,
			RowVersion:  rowVer,
			UpdatedBy:   &actor,
		})
		if err != nil || n == 0 {
			return err
		}
		lines, err := q.ListJournalLines(ctx, gldb.ListJournalLinesParams{
			JournalEntryID: entry.ID,
			PostingDate:    entry.PostingDate,
		})
		if err != nil {
			return err
		}
		if err := validateProfitCenterBalance(lines); err != nil {
			return err
		}
		return upsertBalancesAndEmitOutbox(ctx, q, entry, lines, actor, "", "")
	})
	return n, err
}

// ReverseEntryAndEmit marks a Posted entry Reversed and creates+posts an opposite reversing journal.
func (r *JournalRepository) ReverseEntryAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	orig gldb.GlJournalEntry,
	rowVer int32,
	actor uuid.UUID,
	corrID uuid.UUID,
) (gldb.CreateJournalEntryRow, int64, error) {
	var revRow gldb.CreateJournalEntryRow
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		if err := checkFiscalPeriodOpen(ctx, q, orig.OrganizationID, orig.FiscalPeriodID); err != nil {
			return err
		}
		var err error
		n, err = q.MarkJournalReversed(ctx, gldb.MarkJournalReversedParams{
			ID:          orig.ID,
			PostingDate: orig.PostingDate,
			RowVersion:  rowVer,
			UpdatedBy:   &actor,
		})
		if err != nil || n == 0 {
			return err
		}
		origLines, err := q.ListJournalLines(ctx, gldb.ListJournalLinesParams{
			JournalEntryID: orig.ID,
			PostingDate:    orig.PostingDate,
		})
		if err != nil {
			return err
		}
		if err := validateProfitCenterBalance(origLines); err != nil {
			return err
		}
		revNo := "REV-" + orig.JournalNo
		if len(revNo) > 50 {
			revNo = revNo[:50]
		}
		revIDOrig := orig.ID
		srcModule := "GL"
		srcDoc := orig.JournalNo
		revRow, err = q.CreateJournalEntry(ctx, gldb.CreateJournalEntryParams{
			OrganizationID:          orig.OrganizationID,
			JournalNo:               revNo,
			FinancialOrganizationID: orig.FinancialOrganizationID,
			LedgerID:                orig.LedgerID,
			FiscalPeriodID:          orig.FiscalPeriodID,
			PostingDate:             orig.PostingDate,
			JournalSource:           "Reversal",
			SourceModule:            &srcModule,
			SourceDocumentRef:       &srcDoc,
			CurrencyCode:            orig.CurrencyCode,
			ExchangeRate:            orig.ExchangeRate,
			ReversedEntryID:         &revIDOrig,
			CorrelationID:           corrID,
			CreatedBy:               actor,
		})
		if err != nil {
			return err
		}
		revLines := make([]gldb.ListJournalLinesRow, 0, len(origLines))
		for _, l := range origLines {
			err := q.CreateJournalLine(ctx, gldb.CreateJournalLineParams{
				OrganizationID:    orig.OrganizationID,
				JournalEntryID:    revRow.ID,
				PostingDate:       revRow.PostingDate,
				LineNo:            l.LineNo,
				AccountID:         l.AccountID,
				DebitAmount:       l.CreditAmount,
				CreditAmount:      l.DebitAmount,
				FunctionalAmount:  l.FunctionalAmount,
				CostCenterID:      l.CostCenterID,
				ProfitCenterID:    l.ProfitCenterID,
				BusinessPartnerID: l.BusinessPartnerID,
				Description:       l.Description,
				CreatedBy:         actor,
			})
			if err != nil {
				return err
			}
			revLines = append(revLines, gldb.ListJournalLinesRow{
				LineNo:            l.LineNo,
				AccountID:         l.AccountID,
				DebitAmount:       l.CreditAmount,
				CreditAmount:      l.DebitAmount,
				FunctionalAmount:  l.FunctionalAmount,
				CostCenterID:      l.CostCenterID,
				ProfitCenterID:    l.ProfitCenterID,
				BusinessPartnerID: l.BusinessPartnerID,
				Description:       l.Description,
			})
		}
		if _, err := q.PostJournalEntry(ctx, gldb.PostJournalEntryParams{
			ID:          revRow.ID,
			PostingDate: revRow.PostingDate,
			RowVersion:  revRow.RowVersion,
			UpdatedBy:   &actor,
		}); err != nil {
			return err
		}
		revRow.Status = "Posted"
		revRow.RowVersion++
		revEntry := gldb.GlJournalEntry{
			ID:                      revRow.ID,
			OrganizationID:          orig.OrganizationID,
			JournalNo:               revNo,
			FinancialOrganizationID: orig.FinancialOrganizationID,
			LedgerID:                orig.LedgerID,
			FiscalPeriodID:          orig.FiscalPeriodID,
			PostingDate:             revRow.PostingDate,
			CurrencyCode:            orig.CurrencyCode,
			ReversedEntryID:         &revIDOrig,
			CorrelationID:           corrID,
		}
		return upsertBalancesAndEmitOutbox(ctx, q, revEntry, revLines, actor, "gl.journal.reverse", orig.JournalNo)
	})
	return revRow, n, err
}

// ConsumeAndPost executes auto-posting from subledger events idempotently within a single tx.
func (r *JournalRepository) ConsumeAndPost(
	ctx context.Context,
	scope []uuid.UUID,
	mark gldb.MarkEventProcessedParams,
	entry gldb.CreateJournalEntryParams,
	lines []gldb.CreateJournalLineParams,
	srcEventType, srcDocRef string,
) (bool, error) {
	var applied bool
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		if err := checkFiscalPeriodOpen(ctx, q, entry.OrganizationID, entry.FiscalPeriodID); err != nil {
			return err
		}
		n, err := q.MarkEventProcessed(ctx, mark)
		if err != nil || n == 0 {
			return err
		}
		rules, err := loadSplitRules(ctx, q, entry.OrganizationID)
		if err != nil {
			return err
		}
		lines, err := splitLines(lines, rules)
		if err != nil {
			return err
		}
		row, err := q.CreateJournalEntry(ctx, entry)
		if err != nil {
			return err
		}
		listLines := make([]gldb.ListJournalLinesRow, 0, len(lines))
		for _, l := range lines {
			l.JournalEntryID = row.ID
			l.PostingDate = row.PostingDate
			if err := q.CreateJournalLine(ctx, l); err != nil {
				return err
			}
			listLines = append(listLines, gldb.ListJournalLinesRow{
				LineNo:           l.LineNo,
				AccountID:        l.AccountID,
				DebitAmount:      l.DebitAmount,
				CreditAmount:     l.CreditAmount,
				FunctionalAmount: l.FunctionalAmount,
				ProfitCenterID:   l.ProfitCenterID,
				Description:      l.Description,
			})
		}
		if _, err := q.PostJournalEntry(ctx, gldb.PostJournalEntryParams{
			ID:          row.ID,
			PostingDate: row.PostingDate,
			RowVersion:  row.RowVersion,
			UpdatedBy:   &entry.CreatedBy,
		}); err != nil {
			return err
		}
		fullEntry := gldb.GlJournalEntry{
			ID:                      row.ID,
			OrganizationID:          entry.OrganizationID,
			JournalNo:               entry.JournalNo,
			FinancialOrganizationID: entry.FinancialOrganizationID,
			LedgerID:                entry.LedgerID,
			FiscalPeriodID:          entry.FiscalPeriodID,
			PostingDate:             row.PostingDate,
			CurrencyCode:            entry.CurrencyCode,
			ExchangeRate:            entry.ExchangeRate,
			CorrelationID:           entry.CorrelationID,
		}
		if err := upsertBalancesAndEmitOutbox(ctx, q, fullEntry, listLines, entry.CreatedBy, srcEventType, srcDocRef); err != nil {
			return err
		}
		applied = true
		return nil
	})
	return applied, err
}
