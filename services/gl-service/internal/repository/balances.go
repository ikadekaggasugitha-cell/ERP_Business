package repository

import (
	"context"
	"encoding/json"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *JournalRepository) ListAccountBalances(ctx context.Context, scope []uuid.UUID, ledgerID, periodID uuid.UUID, limit, offset int32) ([]gldb.ListAccountBalancesRow, int64, error) {
	var rows []gldb.ListAccountBalancesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		var err error
		rows, err = q.ListAccountBalances(ctx, gldb.ListAccountBalancesParams{
			LedgerID:       ledgerID,
			FiscalPeriodID: periodID,
			Limit:          limit,
			Offset:         offset,
		})
		if err != nil {
			return err
		}
		total, err = q.CountAccountBalances(ctx, gldb.CountAccountBalancesParams{
			LedgerID:       ledgerID,
			FiscalPeriodID: periodID,
		})
		return err
	})
	return rows, total, err
}

var wellKnownAccountCodes = map[string]string{
	"10000000-0000-0000-0000-0000000000f1": "1120", // AR Control (Asset)
	"10000000-0000-0000-0000-0000000000f2": "4100", // Revenue
	"10000000-0000-0000-0000-0000000000f3": "5100", // Operating Expense
	"10000000-0000-0000-0000-0000000000f4": "2110", // AP Control (Liability)
	"10000000-0000-0000-0000-0000000000f5": "5200", // COGS (Expense)
	"10000000-0000-0000-0000-0000000000f6": "1140", // Inventory (Asset)
	"10000000-0000-0000-0000-0000000000f7": "5300", // Payroll Expense
	"10000000-0000-0000-0000-0000000000f8": "2130", // Payroll Payable (Liability)
	"10000000-0000-0000-0000-0000000000f9": "1210", // Fixed Assets (Asset)
	"10000000-0000-0000-0000-0000000000fa": "1219", // Accumulated Depreciation (Contra-Asset)
	"10000000-0000-0000-0000-0000000000fb": "5400", // Depreciation Expense
	"10000000-0000-0000-0000-0000000000fc": "1110", // Cash / Asset Clearing
}

func functionalDebitCredit(l gldb.ListJournalLinesRow, exRate pgtype.Numeric) (pgtype.Numeric, pgtype.Numeric) {
	zeroNum, _ := platform.ParseNumeric("0")
	drRat := platform.NumericToRat(l.DebitAmount)
	crRat := platform.NumericToRat(l.CreditAmount)
	fn := l.FunctionalAmount
	fnRat := platform.NumericToRat(fn)
	if !fn.Valid || fnRat == nil || fnRat.Sign() <= 0 {
		rateRat := platform.NumericToRat(exRate)
		if rateRat == nil || rateRat.Sign() <= 0 {
			rateRat = big.NewRat(1, 1)
		}
		base := drRat
		if crRat != nil && crRat.Sign() > 0 {
			base = crRat
		}
		if base != nil && base.Sign() > 0 {
			if computed, err := platform.RatToNumeric(new(big.Rat).Mul(base, rateRat), 4); err == nil {
				fn = computed
			}
		} else {
			fn = zeroNum
		}
	}
	if drRat != nil && drRat.Sign() > 0 {
		return fn, zeroNum
	}
	if crRat != nil && crRat.Sign() > 0 {
		return zeroNum, fn
	}
	return zeroNum, zeroNum
}

func upsertBalancesAndEmitOutbox(
	ctx context.Context,
	q *gldb.Queries,
	entry gldb.GlJournalEntry,
	lines []gldb.ListJournalLinesRow,
	actor uuid.UUID,
	srcEventType, srcDocRef string,
) error {
	totDr := new(big.Rat)
	totCr := new(big.Rat)
	linePayloads := make([]map[string]any, 0, len(lines))
	for _, l := range lines {
		totDr.Add(totDr, platform.NumericToRat(l.DebitAmount))
		totCr.Add(totCr, platform.NumericToRat(l.CreditAmount))
		fnDr, fnCr := functionalDebitCredit(l, entry.ExchangeRate)
		if err := q.UpsertAccountBalance(ctx, gldb.UpsertAccountBalanceParams{
			OrganizationID: entry.OrganizationID,
			AccountID:      l.AccountID,
			FiscalPeriodID: entry.FiscalPeriodID,
			LedgerID:       entry.LedgerID,
			PeriodDebit:    fnDr,
			PeriodCredit:   fnCr,
			CreatedBy:      actor,
		}); err != nil {
			return err
		}
		lp := map[string]any{
			"lineNo":           l.LineNo,
			"accountId":        l.AccountID.String(),
			"debitAmount":      platform.FormatNumeric(l.DebitAmount, 4),
			"creditAmount":     platform.FormatNumeric(l.CreditAmount, 4),
			"functionalAmount": platform.FormatNumeric(l.FunctionalAmount, 4),
		}
		if code, ok := wellKnownAccountCodes[l.AccountID.String()]; ok {
			lp["accountCode"] = code
		}
		linePayloads = append(linePayloads, lp)
	}
	payloadMap := map[string]any{
		"journalNo":               entry.JournalNo,
		"postingDate":             entry.PostingDate.Time.Format("2006-01-02"),
		"currencyCode":            entry.CurrencyCode,
		"status":                  "Posted",
		"financialOrganizationId": entry.FinancialOrganizationID.String(),
		"ledgerId":                entry.LedgerID.String(),
		"fiscalPeriodId":          entry.FiscalPeriodID.String(),
		"totalDebit":              totDr.FloatString(4),
		"totalCredit":             totCr.FloatString(4),
		"lines":                   linePayloads,
	}
	if entry.ReversedEntryID != nil {
		payloadMap["reversedEntryId"] = entry.ReversedEntryID.String()
	}
	if srcEventType != "" {
		payloadMap["sourceEventType"] = srcEventType
	}
	if srcDocRef != "" {
		payloadMap["sourceDocumentRef"] = srcDocRef
	}
	payload, err := json.Marshal(payloadMap)
	if err != nil {
		return err
	}
	if err := q.InsertOutbox(ctx, gldb.InsertOutboxParams{
		AggregateType:  "JournalEntry",
		AggregateID:    entry.ID,
		EventType:      "gl.journal.posted",
		Payload:        payload,
		OrganizationID: entry.OrganizationID,
		CorrelationID:  entry.CorrelationID,
	}); err != nil {
		return err
	}
	// Reversal entries additionally emit gl.journal.reversed for audit/SSE;
	// the gl.journal.posted row above keeps feeding the reporting balance projector.
	if entry.ReversedEntryID == nil {
		return nil
	}
	return q.InsertOutbox(ctx, gldb.InsertOutboxParams{
		AggregateType:  "JournalEntry",
		AggregateID:    entry.ID,
		EventType:      "gl.journal.reversed",
		Payload:        payload,
		OrganizationID: entry.OrganizationID,
		CorrelationID:  entry.CorrelationID,
	})
}
