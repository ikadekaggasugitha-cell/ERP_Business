package repository

import (
	"errors"
	"math/big"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func mustNum(t *testing.T, s string) pgtype.Numeric {
	t.Helper()
	n, err := platform.ParseNumeric(s)
	if err != nil {
		t.Fatalf("ParseNumeric(%q): %v", s, err)
	}
	return n
}

func testLine(t *testing.T, no int32, acct uuid.UUID, dr, cr, fn string, pc *uuid.UUID) gldb.CreateJournalLineParams {
	t.Helper()
	return gldb.CreateJournalLineParams{
		OrganizationID:   uuid.New(),
		LineNo:           no,
		AccountID:        acct,
		DebitAmount:      mustNum(t, dr),
		CreditAmount:     mustNum(t, cr),
		FunctionalAmount: mustNum(t, fn),
		ProfitCenterID:   pc,
		CreatedBy:        uuid.New(),
	}
}

func assertPerProfitCenterBalanced(t *testing.T, lines []gldb.CreateJournalLineParams) {
	t.Helper()
	nets := make(map[uuid.UUID]*big.Rat)
	for _, l := range lines {
		pc := bucketKey(l.ProfitCenterID)
		if nets[pc] == nil {
			nets[pc] = new(big.Rat)
		}
		nets[pc].Add(nets[pc], signedAmount(l))
	}
	for pc, net := range nets {
		if net.Sign() != 0 {
			t.Fatalf("profit center %s net=%s, want 0; lines=%+v", pcLabel(pc), net.FloatString(4), lines)
		}
	}
}

func lineTotals(lines []gldb.CreateJournalLineParams) (*big.Rat, *big.Rat) {
	dr, cr := new(big.Rat), new(big.Rat)
	for _, l := range lines {
		dr.Add(dr, platform.NumericToRat(l.DebitAmount))
		cr.Add(cr, platform.NumericToRat(l.CreditAmount))
	}
	return dr, cr
}

func TestSplitLinesSingleProfitCenterUnchanged(t *testing.T) {
	acctAR, acctRev, acctClearing := uuid.New(), uuid.New(), uuid.New()
	pcA := uuid.New()
	rules := map[uuid.UUID]uuid.UUID{acctAR: acctClearing}
	lines := []gldb.CreateJournalLineParams{
		testLine(t, 1, acctAR, "100.0000", "0", "100.0000", &pcA),
		testLine(t, 2, acctRev, "0", "100.0000", "100.0000", &pcA),
	}
	out, err := splitLines(lines, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("len(out)=%d, want 2", len(out))
	}
	for i := range out {
		if out[i].LineNo != lines[i].LineNo || out[i].AccountID != lines[i].AccountID {
			t.Fatalf("line %d changed: %+v", i, out[i])
		}
	}
}

func TestSplitLinesProportionalAcrossProfitCenters(t *testing.T) {
	acctAR, acctRev, acctClearing := uuid.New(), uuid.New(), uuid.New()
	pcA, pcB := uuid.New(), uuid.New()
	rules := map[uuid.UUID]uuid.UUID{acctAR: acctClearing}
	lines := []gldb.CreateJournalLineParams{
		testLine(t, 1, acctAR, "1200.0000", "0", "1200.0000", &pcA),
		testLine(t, 2, acctRev, "0", "700.0000", "700.0000", &pcA),
		testLine(t, 3, acctRev, "0", "500.0000", "500.0000", &pcB),
	}
	out, err := splitLines(lines, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 4 {
		t.Fatalf("len(out)=%d, want 4", len(out))
	}
	assertPerProfitCenterBalanced(t, out)
	dr, cr := lineTotals(out)
	if dr.FloatString(4) != "1200.0000" || cr.FloatString(4) != "1200.0000" {
		t.Fatalf("totals dr=%s cr=%s, want 1200.0000 each", dr.FloatString(4), cr.FloatString(4))
	}
	got := map[uuid.UUID]string{}
	for _, l := range out {
		if l.AccountID == acctAR {
			got[bucketKey(l.ProfitCenterID)] = platform.FormatNumeric(l.DebitAmount, 4) + "/" + platform.FormatNumeric(l.FunctionalAmount, 4)
		}
		if l.AccountID == acctClearing {
			t.Fatalf("unexpected clearing line: %+v", l)
		}
	}
	if got[pcA] != "700.0000/700.0000" || got[pcB] != "500.0000/500.0000" {
		t.Fatalf("AR allocation = %+v, want pcA 700/pcB 500", got)
	}
	for i, l := range out {
		if l.LineNo != int32(i+1) {
			t.Fatalf("line %d lineNo=%d, want %d", i, l.LineNo, i+1)
		}
	}
}

func TestSplitLinesRoundingClearingAndFunctional(t *testing.T) {
	acctAR, acctRev, acctClearing := uuid.New(), uuid.New(), uuid.New()
	pcA, pcB, pcC := uuid.New(), uuid.New(), uuid.New()
	rules := map[uuid.UUID]uuid.UUID{acctAR: acctClearing}
	lines := []gldb.CreateJournalLineParams{
		testLine(t, 1, acctAR, "10.0000", "0", "10.0000", &pcA),
		testLine(t, 2, acctAR, "10.0000", "0", "10.0000", &pcA),
		testLine(t, 3, acctRev, "0", "6.6667", "6.6667", &pcA),
		testLine(t, 4, acctRev, "0", "6.6667", "6.6667", &pcB),
		testLine(t, 5, acctRev, "0", "6.6666", "6.6666", &pcC),
	}
	out, err := splitLines(lines, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertPerProfitCenterBalanced(t, out)
	// Clearing lines only absorb 4-decimal rounding residual: each line's base and
	// functional amount are preserved in total, and clearing debit == credit.
	dr, cr := lineTotals(out)
	if dr.Cmp(cr) != 0 {
		t.Fatalf("totals dr=%s cr=%s, want equal", dr.FloatString(4), cr.FloatString(4))
	}
	fnSum := new(big.Rat)
	clearingCount := 0
	for _, l := range out {
		if l.AccountID == acctClearing {
			clearingCount++
			continue
		}
		fnSum.Add(fnSum, platform.NumericToRat(l.FunctionalAmount))
	}
	if clearingCount == 0 {
		t.Fatalf("expected clearing lines for rounding residual, got none: %+v", out)
	}
	if fnSum.FloatString(4) != "40.0000" {
		t.Fatalf("functional total (non-clearing)=%s, want 40.0000", fnSum.FloatString(4))
	}
}

func TestSplitLinesBalanceSheetOnlyUsesClearing(t *testing.T) {
	acctCash, acctAP, acctClearing := uuid.New(), uuid.New(), uuid.New()
	pcA, pcB := uuid.New(), uuid.New()
	rules := map[uuid.UUID]uuid.UUID{acctCash: acctClearing, acctAP: acctClearing}
	lines := []gldb.CreateJournalLineParams{
		testLine(t, 1, acctCash, "100.0000", "0", "100.0000", &pcA),
		testLine(t, 2, acctAP, "0", "100.0000", "100.0000", &pcB),
	}
	out, err := splitLines(lines, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertPerProfitCenterBalanced(t, out)
	clearingCount := 0
	for _, l := range out {
		if l.AccountID == acctClearing {
			clearingCount++
		}
	}
	if clearingCount != 2 {
		t.Fatalf("clearing lines=%d, want 2; out=%+v", clearingCount, out)
	}
}

func TestSplitLinesUnbalancedWithoutRules(t *testing.T) {
	acctExp := uuid.New()
	pcA, pcB := uuid.New(), uuid.New()
	lines := []gldb.CreateJournalLineParams{
		testLine(t, 1, acctExp, "100.0000", "0", "100.0000", &pcA),
		testLine(t, 2, acctExp, "0", "100.0000", "100.0000", &pcB),
	}
	_, err := splitLines(lines, map[uuid.UUID]uuid.UUID{})
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "GL_SPLIT_UNBALANCED" {
		t.Fatalf("err=%v, want GL_SPLIT_UNBALANCED", err)
	}
}

func TestValidateProfitCenterBalance(t *testing.T) {
	pcA, pcB := uuid.New(), uuid.New()
	cases := []struct {
		name    string
		lines   []gldb.ListJournalLinesRow
		wantErr bool
	}{
		{
			name: "balanced across two profit centers",
			lines: []gldb.ListJournalLinesRow{
				{DebitAmount: mustNum(t, "700.0000"), CreditAmount: mustNum(t, "0"), ProfitCenterID: &pcA},
				{DebitAmount: mustNum(t, "300.0000"), CreditAmount: mustNum(t, "0"), ProfitCenterID: &pcB},
				{DebitAmount: mustNum(t, "0"), CreditAmount: mustNum(t, "700.0000"), ProfitCenterID: &pcA},
				{DebitAmount: mustNum(t, "0"), CreditAmount: mustNum(t, "300.0000"), ProfitCenterID: &pcB},
			},
		},
		{
			name: "unbalanced across two profit centers",
			lines: []gldb.ListJournalLinesRow{
				{DebitAmount: mustNum(t, "700.0000"), CreditAmount: mustNum(t, "0"), ProfitCenterID: &pcA},
				{DebitAmount: mustNum(t, "300.0000"), CreditAmount: mustNum(t, "0"), ProfitCenterID: &pcB},
				{DebitAmount: mustNum(t, "0"), CreditAmount: mustNum(t, "1000.0000"), ProfitCenterID: &pcA},
			},
			wantErr: true,
		},
		{
			name: "single profit center unbalanced passes",
			lines: []gldb.ListJournalLinesRow{
				{DebitAmount: mustNum(t, "100.0000"), CreditAmount: mustNum(t, "0"), ProfitCenterID: &pcA},
				{DebitAmount: mustNum(t, "0"), CreditAmount: mustNum(t, "100.0000")},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateProfitCenterBalance(tc.lines)
			if tc.wantErr {
				var apiErr *httpx.APIError
				if !errors.As(err, &apiErr) || apiErr.Code != "GL_SPLIT_UNBALANCED" {
					t.Fatalf("err=%v, want GL_SPLIT_UNBALANCED", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
		})
	}
}
