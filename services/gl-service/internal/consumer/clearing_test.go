package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type fakeResolver struct {
	accounts map[string]uuid.UUID
	errs     map[string]error
	err      error
	calls    []string
}

func (f *fakeResolver) Resolve(_ context.Context, _ uuid.UUID, key string) (uuid.UUID, bool, error) {
	f.calls = append(f.calls, key)
	if f.err != nil {
		return uuid.Nil, false, f.err
	}
	if err := f.errs[key]; err != nil {
		return uuid.Nil, false, err
	}
	id, ok := f.accounts[key]
	return id, ok, nil
}

func doesCall(calls []string, key string) bool {
	for _, c := range calls {
		if c == key {
			return true
		}
	}
	return false
}

func mustNumeric(t *testing.T, raw string) pgtype.Numeric {
	t.Helper()
	n, err := platform.ParseNumeric(raw)
	if err != nil {
		t.Fatalf("ParseNumeric(%q): %v", raw, err)
	}
	return n
}

func mustDate(t *testing.T, raw string) pgtype.Date {
	t.Helper()
	d, err := platform.ParseDate(raw)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", raw, err)
	}
	return d
}

func testEnvelope(t *testing.T, org, eventID uuid.UUID, eventType string, payload map[string]any) eventbus.Envelope {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return eventbus.Envelope{
		EventID:        eventID.String(),
		EventType:      eventType,
		OrganizationID: org.String(),
		OccurredAt:     time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC),
		Data:           data,
	}
}

func assertLine(t *testing.T, l gldb.CreateJournalLineParams, account uuid.UUID, debit, credit, functional string) {
	t.Helper()
	if l.AccountID != account {
		t.Errorf("line %d account = %s, want %s", l.LineNo, l.AccountID, account)
	}
	if got := platform.FormatNumeric(l.DebitAmount, 4); got != debit {
		t.Errorf("line %d debit = %s, want %s", l.LineNo, got, debit)
	}
	if got := platform.FormatNumeric(l.CreditAmount, 4); got != credit {
		t.Errorf("line %d credit = %s, want %s", l.LineNo, got, credit)
	}
	if got := platform.FormatNumeric(l.FunctionalAmount, 4); got != functional {
		t.Errorf("line %d functional = %s, want %s", l.LineNo, got, functional)
	}
}

func assertJournalBalanced(t *testing.T, j repository.JournalSpec) {
	t.Helper()
	var dr, cr, fnDr, fnCr big.Rat
	for _, l := range j.Lines {
		d := platform.NumericToRat(l.DebitAmount)
		c := platform.NumericToRat(l.CreditAmount)
		f := platform.NumericToRat(l.FunctionalAmount)
		dr.Add(&dr, d)
		cr.Add(&cr, c)
		if d.Sign() > 0 {
			fnDr.Add(&fnDr, f)
		}
		if c.Sign() > 0 {
			fnCr.Add(&fnCr, f)
		}
	}
	if dr.Sign() <= 0 || dr.Cmp(&cr) != 0 {
		t.Errorf("journal %s unbalanced doc: dr=%s cr=%s", j.Entry.JournalNo, dr.FloatString(4), cr.FloatString(4))
	}
	if fnDr.Cmp(&fnCr) != 0 {
		t.Errorf("journal %s unbalanced functional: dr=%s cr=%s", j.Entry.JournalNo, fnDr.FloatString(4), fnCr.FloatString(4))
	}
}

func TestGoodsReceivedPlanUsesResolverAndFallback(t *testing.T) {
	org, eventID := uuid.New(), uuid.New()
	grID, vendorID, periodID := uuid.New(), uuid.New(), uuid.New()
	resolvedInv, resolvedGRIR := uuid.New(), uuid.New()
	payload := map[string]any{
		"grId":           grID.String(),
		"grNo":           "GR-100",
		"poNo":           "PO-100",
		"vendorId":       vendorID.String(),
		"currencyCode":   "USD",
		"exchangeRate":   "15000",
		"amount":         "100.0000",
		"fiscalPeriodId": periodID.String(),
	}

	t.Run("uses matrix accounts and creates clearing records", func(t *testing.T) {
		st := &fakeConsumerStore{}
		c := NewHandler(st)
		res := &fakeResolver{accounts: map[string]uuid.UUID{"BSX": resolvedInv, "WRX": resolvedGRIR}}
		c.resolver = res

		if err := c.handle(context.Background(), testEnvelope(t, org, eventID, "procurement.goods.received", payload)); err != nil {
			t.Fatalf("handle goods received: %v", err)
		}
		if len(res.calls) != 2 || res.calls[0] != "BSX" || res.calls[1] != "WRX" {
			t.Fatalf("resolver calls = %v, want [BSX WRX]", res.calls)
		}
		if len(st.plans) != 1 {
			t.Fatalf("plans = %d, want 1", len(st.plans))
		}
		plan := st.plans[0]
		if plan.Mark.EventID != eventID || plan.Mark.EventType != "procurement.goods.received" {
			t.Errorf("unexpected mark: %+v", plan.Mark)
		}
		if len(plan.Journals) != 1 {
			t.Fatalf("journals = %d, want 1", len(plan.Journals))
		}
		j := plan.Journals[0]
		if j.Entry.OrganizationID != org || j.Entry.FiscalPeriodID != periodID ||
			j.Entry.CurrencyCode != "USD" || platform.FormatNumeric(j.Entry.ExchangeRate, 8) != "15000.00000000" {
			t.Errorf("unexpected header: %+v", j.Entry)
		}
		if got := platform.FormatDate(j.Entry.PostingDate); got != "2026-03-05" {
			t.Errorf("posting date = %s, want 2026-03-05", got)
		}
		if len(j.Lines) != 2 {
			t.Fatalf("lines = %d, want 2", len(j.Lines))
		}
		assertLine(t, j.Lines[0], resolvedInv, "100.0000", "0.0000", "1500000.0000")
		assertLine(t, j.Lines[1], resolvedGRIR, "0.0000", "100.0000", "1500000.0000")
		assertJournalBalanced(t, j)

		if len(plan.GRIRCreates) != 1 {
			t.Fatalf("grir creates = %d, want 1", len(plan.GRIRCreates))
		}
		g := plan.GRIRCreates[0].Params
		if g.OrganizationID != org || g.GoodsReceiptID == nil || *g.GoodsReceiptID != grID ||
			g.GoodsReceiptRef != "GR-100" || g.PoRef == nil || *g.PoRef != "PO-100" ||
			g.VendorID == nil || *g.VendorID != vendorID || g.CurrencyCode != "USD" ||
			g.Status != "Open" || platform.FormatNumeric(g.ClearedAmount, 4) != "0.0000" ||
			platform.FormatNumeric(g.RemainingAmount, 4) != "100.0000" ||
			platform.FormatNumeric(g.ReceiptAmount, 4) != "100.0000" ||
			platform.FormatNumeric(g.ExchangeRate, 8) != "15000.00000000" {
			t.Errorf("unexpected grir clearing: %+v", g)
		}
		if plan.GRIRCreates[0].JournalIndex != 0 {
			t.Errorf("grir journal index = %d, want 0", plan.GRIRCreates[0].JournalIndex)
		}
		if len(plan.OpenItemCreates) != 1 {
			t.Fatalf("open item creates = %d, want 1", len(plan.OpenItemCreates))
		}
		oi := plan.OpenItemCreates[0]
		if oi.JournalIndex != 0 || oi.LineNo != 2 {
			t.Errorf("open item link = journal %d line %d, want 0/2", oi.JournalIndex, oi.LineNo)
		}
		p := oi.Params
		if p.OrganizationID != org || p.AccountID != resolvedGRIR || p.SourceModule != "GRIR" ||
			p.SourceDocumentID == nil || *p.SourceDocumentID != grID || p.SourceDocumentRef != "GR-100" ||
			p.Side != "Credit" || p.CurrencyCode != "USD" ||
			platform.FormatNumeric(p.ExchangeRate, 8) != "15000.00000000" ||
			platform.FormatNumeric(p.OriginalAmount, 4) != "100.0000" ||
			platform.FormatNumeric(p.RemainingAmount, 4) != "100.0000" ||
			platform.FormatNumeric(p.OriginalFunctionalAmount, 4) != "1500000.0000" ||
			platform.FormatNumeric(p.RemainingFunctionalAmount, 4) != "1500000.0000" ||
			p.BusinessPartnerID == nil || *p.BusinessPartnerID != vendorID || p.Status != "Open" {
			t.Errorf("unexpected grir open item: %+v", p)
		}
	})

	t.Run("resolver miss falls back to env defaults", func(t *testing.T) {
		st := &fakeConsumerStore{}
		c := NewHandler(st)
		c.resolver = &fakeResolver{}
		missPayload := map[string]any{
			"grNo":         "GR-101",
			"currencyCode": "IDR",
			"amount":       "50.0000",
		}
		if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "procurement.goods.received", missPayload)); err != nil {
			t.Fatalf("handle with resolver miss: %v", err)
		}
		if len(st.plans) != 1 || len(st.plans[0].Journals[0].Lines) != 2 {
			t.Fatalf("unexpected plan count: %d", len(st.plans))
		}
		if st.plans[0].Journals[0].Lines[0].AccountID != acctInventory ||
			st.plans[0].Journals[0].Lines[1].AccountID != acctGRIR {
			t.Fatalf("expected default inventory/grir accounts")
		}
	})

	t.Run("resolver error fails the event", func(t *testing.T) {
		st := &fakeConsumerStore{}
		c := NewHandler(st)
		c.resolver = &fakeResolver{err: errors.New("coa unavailable")}
		err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "procurement.goods.received", payload))
		if err == nil || !contains(err.Error(), "coa unavailable") {
			t.Fatalf("handle error = %v, want resolver error", err)
		}
		if len(st.plans) != 0 {
			t.Fatalf("expected no plan when resolver fails")
		}
	})
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestAPInvoiceFallbackCreatesOpenItem(t *testing.T) {
	org, eventID, invoiceID, vendorID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	payload := map[string]any{
		"invoiceId":        invoiceID.String(),
		"invoiceNo":        "PI-LEGACY",
		"vendorId":         vendorID.String(),
		"invoiceDate":      "2026-03-10",
		"dueDate":          "2026-04-10",
		"currencyCode":     "USD",
		"exchangeRate":     "15000.00000000",
		"totalAmount":      "100.0000",
		"purchaseOrderRef": "PO-1",
	}
	st := &fakeConsumerStore{}
	c := NewHandler(st)
	if err := c.handle(context.Background(), testEnvelope(t, org, eventID, "ap.invoice.recorded", payload)); err != nil {
		t.Fatalf("handle AP invoice: %v", err)
	}
	if len(st.plans) != 1 {
		t.Fatalf("plans = %d, want 1", len(st.plans))
	}
	plan := st.plans[0]
	if len(plan.Journals) != 1 || len(plan.Journals[0].Lines) != 2 {
		t.Fatalf("unexpected journals: %+v", plan.Journals)
	}
	assertLine(t, plan.Journals[0].Lines[0], acctExpense, "100.0000", "0.0000", "1500000.0000")
	assertLine(t, plan.Journals[0].Lines[1], acctAPControl, "0.0000", "100.0000", "1500000.0000")
	assertJournalBalanced(t, plan.Journals[0])
	if len(plan.OpenItemCreates) != 1 {
		t.Fatalf("open item creates = %d, want 1", len(plan.OpenItemCreates))
	}
	oi := plan.OpenItemCreates[0]
	if oi.JournalIndex != 0 || oi.LineNo != 2 {
		t.Errorf("open item link = %d/%d, want 0/2", oi.JournalIndex, oi.LineNo)
	}
	p := oi.Params
	if p.AccountID != acctAPControl || p.SourceModule != "AP" || p.SourceDocumentID == nil ||
		*p.SourceDocumentID != invoiceID || p.SourceDocumentRef != "PI-LEGACY" || p.Side != "Credit" ||
		p.CurrencyCode != "USD" || platform.FormatNumeric(p.ExchangeRate, 8) != "15000.00000000" ||
		platform.FormatNumeric(p.OriginalAmount, 4) != "100.0000" ||
		platform.FormatNumeric(p.RemainingAmount, 4) != "100.0000" ||
		platform.FormatNumeric(p.OriginalFunctionalAmount, 4) != "1500000.0000" ||
		platform.FormatNumeric(p.RemainingFunctionalAmount, 4) != "1500000.0000" ||
		p.BusinessPartnerID == nil || *p.BusinessPartnerID != vendorID ||
		platform.FormatDate(p.DueDate) != "2026-04-10" || p.Status != "Open" {
		t.Errorf("unexpected AP open item: %+v", p)
	}
	if len(plan.GRIRUpdates) != 0 || len(plan.OpenItemUpdates) != 0 || len(plan.ClearingDocs) != 0 {
		t.Errorf("fallback invoice should not touch clearing state")
	}
}

func newGRIRState(t *testing.T, org uuid.UUID, ref, amount, functional, rate string) repository.GRIRState {
	t.Helper()
	return repository.GRIRState{
		Clearing: gldb.GlGrIrClearing{
			ID:              uuid.New(),
			OrganizationID:  org,
			GoodsReceiptRef: ref,
			CurrencyCode:    "USD",
			ExchangeRate:    mustNumeric(t, rate),
			ReceiptAmount:   mustNumeric(t, amount),
			ClearedAmount:   mustNumeric(t, "0"),
			RemainingAmount: mustNumeric(t, amount),
			ReceiptDate:     mustDate(t, "2026-03-05"),
			Status:          "Open",
			RowVersion:      7,
		},
		OpenItem: gldb.GlOpenItem{
			ID:                        uuid.New(),
			OrganizationID:            org,
			AccountID:                 acctGRIR,
			SourceModule:              "GRIR",
			SourceDocumentRef:         ref,
			Side:                      "Credit",
			CurrencyCode:              "USD",
			ExchangeRate:              mustNumeric(t, rate),
			OriginalAmount:            mustNumeric(t, amount),
			RemainingAmount:           mustNumeric(t, amount),
			OriginalFunctionalAmount:  mustNumeric(t, functional),
			RemainingFunctionalAmount: mustNumeric(t, functional),
			Status:                    "Open",
			RowVersion:                9,
		},
	}
}

func TestAPInvoiceAgainstGRIRClearing(t *testing.T) {
	org, invoiceID, vendorID := uuid.New(), uuid.New(), uuid.New()

	t.Run("partial invoice keeps GRIR residual and books FX gain", func(t *testing.T) {
		state := newGRIRState(t, org, "GR-1", "100.0000", "1500000.0000", "15000")
		st := &fakeConsumerStore{grir: map[string]repository.GRIRState{"GR-1": state}}
		customGain := uuid.New()
		c := NewHandler(st)
		res := &fakeResolver{accounts: map[string]uuid.UUID{"FXG": customGain}}
		c.resolver = res
		payload := map[string]any{
			"invoiceId":       invoiceID.String(),
			"invoiceNo":       "PI-PARTIAL",
			"vendorId":        vendorID.String(),
			"invoiceDate":     "2026-03-12",
			"dueDate":         "2026-04-12",
			"currencyCode":    "USD",
			"exchangeRate":    "14000",
			"totalAmount":     "60.0000",
			"goodsReceiptRef": "GR-1",
		}
		if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "ap.invoice.recorded", payload)); err != nil {
			t.Fatalf("handle AP invoice against GRIR: %v", err)
		}
		if len(res.calls) != 1 || res.calls[0] != "FXG" {
			t.Fatalf("resolver calls = %v, want [FXG]", res.calls)
		}
		if len(st.plans) != 1 {
			t.Fatalf("plans = %d, want 1", len(st.plans))
		}
		plan := st.plans[0]
		if len(plan.Journals) != 2 {
			t.Fatalf("journals = %d, want 2 (main + FX)", len(plan.Journals))
		}
		main := plan.Journals[0]
		if len(main.Lines) != 2 {
			t.Fatalf("main lines = %d, want 2", len(main.Lines))
		}
		assertLine(t, main.Lines[0], acctGRIR, "60.0000", "0.0000", "840000.0000")
		assertLine(t, main.Lines[1], acctAPControl, "0.0000", "60.0000", "840000.0000")
		assertJournalBalanced(t, main)

		fx := plan.Journals[1]
		if fx.Entry.JournalSource != "SubLedger" || fx.Entry.CurrencyCode != "IDR" ||
			platform.FormatNumeric(fx.Entry.ExchangeRate, 8) != "1.00000000" {
			t.Errorf("unexpected FX journal header: %+v", fx.Entry)
		}
		if len(fx.Lines) != 2 {
			t.Fatalf("fx lines = %d, want 2", len(fx.Lines))
		}
		assertLine(t, fx.Lines[0], acctGRIR, "60000.0000", "0.0000", "60000.0000")
		assertLine(t, fx.Lines[1], customGain, "0.0000", "60000.0000", "60000.0000")
		assertJournalBalanced(t, fx)

		if len(plan.OpenItemCreates) != 1 {
			t.Fatalf("AP open item creates = %d, want 1", len(plan.OpenItemCreates))
		}
		ap := plan.OpenItemCreates[0]
		if ap.JournalIndex != 0 || ap.LineNo != 2 {
			t.Errorf("AP open item link = %d/%d, want 0/2", ap.JournalIndex, ap.LineNo)
		}
		p := ap.Params
		if p.AccountID != acctAPControl || p.SourceModule != "AP" || p.SourceDocumentID == nil ||
			*p.SourceDocumentID != invoiceID || p.SourceDocumentRef != "PI-PARTIAL" ||
			p.Side != "Credit" || platform.FormatNumeric(p.OriginalAmount, 4) != "60.0000" ||
			platform.FormatNumeric(p.OriginalFunctionalAmount, 4) != "840000.0000" ||
			platform.FormatNumeric(p.RemainingFunctionalAmount, 4) != "840000.0000" ||
			platform.FormatNumeric(p.ExchangeRate, 8) != "14000.00000000" {
			t.Errorf("unexpected AP open item: %+v", p)
		}

		if len(plan.GRIRUpdates) != 1 {
			t.Fatalf("GRIR updates = %d, want 1", len(plan.GRIRUpdates))
		}
		gu := plan.GRIRUpdates[0]
		if gu.ID != state.Clearing.ID || gu.RowVersion != 7 ||
			platform.FormatNumeric(gu.ClearedAmount, 4) != "60.0000" ||
			platform.FormatNumeric(gu.RemainingAmount, 4) != "40.0000" ||
			gu.Status != "PartiallyCleared" {
			t.Errorf("unexpected GRIR update: %+v", gu)
		}
		if len(plan.OpenItemUpdates) != 1 {
			t.Fatalf("open item updates = %d, want 1", len(plan.OpenItemUpdates))
		}
		ou := plan.OpenItemUpdates[0]
		if ou.ID != state.OpenItem.ID || ou.RowVersion != 9 ||
			platform.FormatNumeric(ou.RemainingAmount, 4) != "40.0000" ||
			platform.FormatNumeric(ou.RemainingFunctionalAmount, 4) != "600000.0000" ||
			ou.Status != "PartiallyCleared" {
			t.Errorf("unexpected open item update: %+v", ou)
		}
		if len(plan.ClearingDocs) != 1 {
			t.Fatalf("clearing docs = %d, want 1", len(plan.ClearingDocs))
		}
		cd := plan.ClearingDocs[0]
		if cd.JournalIndex != 0 || cd.FXJournalIndex != 1 {
			t.Errorf("clearing doc journal links = %d/%d, want 0/1", cd.JournalIndex, cd.FXJournalIndex)
		}
		cp := cd.Params
		if cp.OpenItemID != state.OpenItem.ID || cp.GrIrClearingID == nil || *cp.GrIrClearingID != state.Clearing.ID ||
			cp.ClearingType != "GRIR_INVOICE" || platform.FormatDate(cp.ClearingDate) != "2026-03-12" ||
			cp.SourceDocumentRef == nil || *cp.SourceDocumentRef != "PI-PARTIAL" ||
			platform.FormatNumeric(cp.ClearingAmount, 4) != "60.0000" ||
			platform.FormatNumeric(cp.DiscountAmount, 4) != "0.0000" ||
			platform.FormatNumeric(cp.FunctionalAmount, 4) != "900000.0000" ||
			platform.FormatNumeric(cp.RemainingAmount, 4) != "40.0000" ||
			platform.FormatNumeric(cp.FxGainLossAmount, 4) != "60000.0000" {
			t.Errorf("unexpected clearing document: %+v", cp)
		}
	})

	t.Run("full invoice with price difference and FX loss", func(t *testing.T) {
		state := newGRIRState(t, org, "GR-2", "100.0000", "1500000.0000", "15000")
		st := &fakeConsumerStore{grir: map[string]repository.GRIRState{"GR-2": state}}
		customPRD, customLoss := uuid.New(), uuid.New()
		c := NewHandler(st)
		res := &fakeResolver{accounts: map[string]uuid.UUID{"PRD": customPRD, "FXL": customLoss}}
		c.resolver = res
		payload := map[string]any{
			"invoiceId":       invoiceID.String(),
			"invoiceNo":       "PI-FULL",
			"vendorId":        vendorID.String(),
			"invoiceDate":     "2026-03-13",
			"dueDate":         "2026-04-13",
			"currencyCode":    "USD",
			"exchangeRate":    "16000",
			"totalAmount":     "120.0000",
			"goodsReceiptRef": "GR-2",
		}
		if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "ap.invoice.recorded", payload)); err != nil {
			t.Fatalf("handle AP invoice full clearing: %v", err)
		}
		if !doesCall(res.calls, "PRD") || !doesCall(res.calls, "FXL") {
			t.Fatalf("resolver calls = %v, want PRD and FXL", res.calls)
		}
		if len(st.plans) != 1 || len(st.plans[0].Journals) != 2 {
			t.Fatalf("unexpected plan journals: %d", len(st.plans))
		}
		plan := st.plans[0]
		main := plan.Journals[0]
		if len(main.Lines) != 3 {
			t.Fatalf("main lines = %d, want 3", len(main.Lines))
		}
		assertLine(t, main.Lines[0], acctGRIR, "100.0000", "0.0000", "1600000.0000")
		assertLine(t, main.Lines[1], customPRD, "20.0000", "0.0000", "320000.0000")
		assertLine(t, main.Lines[2], acctAPControl, "0.0000", "120.0000", "1920000.0000")
		assertJournalBalanced(t, main)

		fx := plan.Journals[1]
		if len(fx.Lines) != 2 {
			t.Fatalf("fx lines = %d, want 2", len(fx.Lines))
		}
		assertLine(t, fx.Lines[0], customLoss, "100000.0000", "0.0000", "100000.0000")
		assertLine(t, fx.Lines[1], acctGRIR, "0.0000", "100000.0000", "100000.0000")
		assertJournalBalanced(t, fx)

		if len(plan.OpenItemCreates) != 1 {
			t.Fatalf("AP open item creates = %d, want 1", len(plan.OpenItemCreates))
		}
		ap := plan.OpenItemCreates[0]
		if ap.LineNo != 3 {
			t.Errorf("AP open item line = %d, want 3", ap.LineNo)
		}
		if platform.FormatNumeric(ap.Params.OriginalAmount, 4) != "120.0000" ||
			platform.FormatNumeric(ap.Params.OriginalFunctionalAmount, 4) != "1920000.0000" {
			t.Errorf("unexpected AP open item amounts: %+v", ap.Params)
		}
		if len(plan.GRIRUpdates) != 1 || plan.GRIRUpdates[0].Status != "Cleared" ||
			platform.FormatNumeric(plan.GRIRUpdates[0].ClearedAmount, 4) != "100.0000" ||
			platform.FormatNumeric(plan.GRIRUpdates[0].RemainingAmount, 4) != "0.0000" {
			t.Errorf("unexpected GRIR update: %+v", plan.GRIRUpdates)
		}
		if len(plan.OpenItemUpdates) != 1 || plan.OpenItemUpdates[0].Status != "Cleared" ||
			platform.FormatNumeric(plan.OpenItemUpdates[0].RemainingAmount, 4) != "0.0000" ||
			platform.FormatNumeric(plan.OpenItemUpdates[0].RemainingFunctionalAmount, 4) != "0.0000" {
			t.Errorf("unexpected open item update: %+v", plan.OpenItemUpdates)
		}
		cp := plan.ClearingDocs[0].Params
		if platform.FormatNumeric(cp.ClearingAmount, 4) != "100.0000" ||
			platform.FormatNumeric(cp.FunctionalAmount, 4) != "1500000.0000" ||
			platform.FormatNumeric(cp.RemainingAmount, 4) != "0.0000" ||
			platform.FormatNumeric(cp.FxGainLossAmount, 4) != "-100000.0000" {
			t.Errorf("unexpected clearing doc: %+v", cp)
		}
	})
}

func TestARInvoiceCreatesOpenItem(t *testing.T) {
	org, eventID, invoiceID, customerID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	st := &fakeConsumerStore{}
	c := NewHandler(st)
	payload := map[string]any{
		"invoiceId":    invoiceID.String(),
		"invoiceNo":    "SI-1",
		"customerId":   customerID.String(),
		"invoiceDate":  "2026-03-11",
		"dueDate":      "2026-04-15",
		"currencyCode": "USD",
		"exchangeRate": "16500",
		"totalAmount":  "200.0000",
	}
	if err := c.handle(context.Background(), testEnvelope(t, org, eventID, "ar.invoice.issued", payload)); err != nil {
		t.Fatalf("handle AR invoice: %v", err)
	}
	if len(st.plans) != 1 {
		t.Fatalf("plans = %d, want 1", len(st.plans))
	}
	plan := st.plans[0]
	if len(plan.Journals) != 1 || len(plan.Journals[0].Lines) != 2 {
		t.Fatalf("unexpected journals: %+v", plan.Journals)
	}
	assertLine(t, plan.Journals[0].Lines[0], acctARControl, "200.0000", "0.0000", "3300000.0000")
	assertLine(t, plan.Journals[0].Lines[1], acctRevenue, "0.0000", "200.0000", "3300000.0000")
	assertJournalBalanced(t, plan.Journals[0])
	if len(plan.OpenItemCreates) != 1 {
		t.Fatalf("open item creates = %d, want 1", len(plan.OpenItemCreates))
	}
	oi := plan.OpenItemCreates[0]
	if oi.JournalIndex != 0 || oi.LineNo != 1 {
		t.Errorf("open item link = %d/%d, want 0/1", oi.JournalIndex, oi.LineNo)
	}
	p := oi.Params
	if p.AccountID != acctARControl || p.SourceModule != "AR" || p.SourceDocumentID == nil ||
		*p.SourceDocumentID != invoiceID || p.SourceDocumentRef != "SI-1" || p.Side != "Debit" ||
		p.CurrencyCode != "USD" || platform.FormatNumeric(p.ExchangeRate, 8) != "16500.00000000" ||
		platform.FormatNumeric(p.OriginalAmount, 4) != "200.0000" ||
		platform.FormatNumeric(p.RemainingAmount, 4) != "200.0000" ||
		platform.FormatNumeric(p.OriginalFunctionalAmount, 4) != "3300000.0000" ||
		platform.FormatNumeric(p.RemainingFunctionalAmount, 4) != "3300000.0000" ||
		p.BusinessPartnerID == nil || *p.BusinessPartnerID != customerID ||
		platform.FormatDate(p.DueDate) != "2026-04-15" || p.Status != "Open" {
		t.Errorf("unexpected AR open item: %+v", p)
	}
}

func openItemForPayment(t *testing.T, org, account uuid.UUID, module, side, ref, amount, functional, rate string, rowVer int32) gldb.GlOpenItem {
	t.Helper()
	return gldb.GlOpenItem{
		ID:                        uuid.New(),
		OrganizationID:            org,
		AccountID:                 account,
		SourceModule:              module,
		SourceDocumentRef:         ref,
		Side:                      side,
		CurrencyCode:              "USD",
		ExchangeRate:              mustNumeric(t, rate),
		OriginalAmount:            mustNumeric(t, amount),
		RemainingAmount:           mustNumeric(t, amount),
		OriginalFunctionalAmount:  mustNumeric(t, functional),
		RemainingFunctionalAmount: mustNumeric(t, functional),
		Status:                    "Open",
		RowVersion:                rowVer,
	}
}

func TestPaymentSettledAPSkontoFullClear(t *testing.T) {
	org := uuid.New()
	item := openItemForPayment(t, org, acctAPControl, "AP", "Credit", "PI-1", "100.0000", "1500000.0000", "15000", 4)
	st := &fakeConsumerStore{openItems: map[string]gldb.GlOpenItem{"AP|PI-1|Credit": item}}
	customDiscount := uuid.New()
	res := &fakeResolver{accounts: map[string]uuid.UUID{"SKT": customDiscount}}
	c := NewHandler(st)
	c.resolver = res
	bankGL := uuid.New()
	payload := map[string]any{
		"paymentNo":    "PAY-AP-1",
		"paymentType":  "Outgoing",
		"amount":       "95.0000",
		"exchangeRate": "15000",
		"currencyCode": "USD",
		"paymentDate":  "2026-03-20",
		"glAccountId":  bankGL.String(),
		"allocations": []map[string]any{{
			"targetDocumentRef": "PI-1",
			"invoiceType":       "AP",
			"allocatedAmount":   "95.0000",
			"discountAmount":    "5.0000",
		}},
	}
	if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "treasury.payment.settled", payload)); err != nil {
		t.Fatalf("handle AP skonto payment: %v", err)
	}
	if len(res.calls) != 1 || res.calls[0] != "SKT" {
		t.Fatalf("resolver calls = %v, want [SKT]", res.calls)
	}
	if len(st.plans) != 1 {
		t.Fatalf("plans = %d, want 1", len(st.plans))
	}
	plan := st.plans[0]
	if len(plan.Journals) != 1 {
		t.Fatalf("journals = %d, want 1", len(plan.Journals))
	}
	j := plan.Journals[0]
	if j.SourceEventType != "treasury.payment.settled" || j.SourceDocRef != "PAY-AP-1" {
		t.Errorf("unexpected source ref: %q %q", j.SourceEventType, j.SourceDocRef)
	}
	if len(j.Lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(j.Lines))
	}
	assertLine(t, j.Lines[0], acctAPControl, "100.0000", "0.0000", "1500000.0000")
	assertLine(t, j.Lines[1], bankGL, "0.0000", "95.0000", "1425000.0000")
	assertLine(t, j.Lines[2], customDiscount, "0.0000", "5.0000", "75000.0000")
	assertJournalBalanced(t, j)

	if len(plan.OpenItemUpdates) != 1 {
		t.Fatalf("open item updates = %d, want 1", len(plan.OpenItemUpdates))
	}
	ou := plan.OpenItemUpdates[0]
	if ou.ID != item.ID || ou.RowVersion != 4 || ou.Status != "Cleared" ||
		platform.FormatNumeric(ou.RemainingAmount, 4) != "0.0000" ||
		platform.FormatNumeric(ou.RemainingFunctionalAmount, 4) != "0.0000" {
		t.Errorf("unexpected open item update: %+v", ou)
	}
	if len(plan.ClearingDocs) != 1 {
		t.Fatalf("clearing docs = %d, want 1", len(plan.ClearingDocs))
	}
	cd := plan.ClearingDocs[0]
	if cd.JournalIndex != 0 || cd.FXJournalIndex != -1 {
		t.Errorf("clearing doc journal links = %d/%d, want 0/-1", cd.JournalIndex, cd.FXJournalIndex)
	}
	cp := cd.Params
	if cp.OpenItemID != item.ID || cp.GrIrClearingID != nil || cp.ClearingType != "PAYMENT" ||
		platform.FormatDate(cp.ClearingDate) != "2026-03-20" ||
		cp.SourceDocumentRef == nil || *cp.SourceDocumentRef != "PAY-AP-1" ||
		platform.FormatNumeric(cp.ClearingAmount, 4) != "100.0000" ||
		platform.FormatNumeric(cp.DiscountAmount, 4) != "5.0000" ||
		platform.FormatNumeric(cp.FunctionalAmount, 4) != "1500000.0000" ||
		platform.FormatNumeric(cp.RemainingAmount, 4) != "0.0000" ||
		platform.FormatNumeric(cp.FxGainLossAmount, 4) != "0.0000" {
		t.Errorf("unexpected clearing document: %+v", cp)
	}
}

func TestPaymentSettledAPPartialFXAndUnallocated(t *testing.T) {
	org := uuid.New()
	itemAcct := uuid.New()
	item := openItemForPayment(t, org, itemAcct, "AP", "Credit", "PI-2", "100.0000", "1500000.0000", "15000", 5)
	st := &fakeConsumerStore{openItems: map[string]gldb.GlOpenItem{"AP|PI-2|Credit": item}}
	customLoss := uuid.New()
	res := &fakeResolver{accounts: map[string]uuid.UUID{"FXL": customLoss}}
	c := NewHandler(st)
	c.resolver = res
	bankGL := uuid.New()
	payload := map[string]any{
		"paymentNo":    "PAY-AP-2",
		"paymentType":  "Outgoing",
		"amount":       "60.0000",
		"exchangeRate": "16000",
		"currencyCode": "USD",
		"paymentDate":  "2026-03-21",
		"glAccountId":  bankGL.String(),
		"allocations": []map[string]any{{
			"invoiceId":       "PI-2",
			"invoiceType":     "AP",
			"allocatedAmount": "50.0000",
		}},
	}
	if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "treasury.payment.settled", payload)); err != nil {
		t.Fatalf("handle AP partial FX payment: %v", err)
	}
	if len(res.calls) != 1 || res.calls[0] != "FXL" {
		t.Fatalf("resolver calls = %v, want [FXL]", res.calls)
	}
	if len(st.plans) != 1 || len(st.plans[0].Journals) != 2 {
		t.Fatalf("unexpected plan journals: %d", len(st.plans))
	}
	plan := st.plans[0]
	main := plan.Journals[0]
	if len(main.Lines) != 3 {
		t.Fatalf("main lines = %d, want 3", len(main.Lines))
	}
	assertLine(t, main.Lines[0], itemAcct, "50.0000", "0.0000", "800000.0000")
	assertLine(t, main.Lines[1], acctAPControl, "10.0000", "0.0000", "160000.0000")
	assertLine(t, main.Lines[2], bankGL, "0.0000", "60.0000", "960000.0000")
	assertJournalBalanced(t, main)

	fx := plan.Journals[1]
	if len(fx.Lines) != 2 {
		t.Fatalf("fx lines = %d, want 2", len(fx.Lines))
	}
	assertLine(t, fx.Lines[0], customLoss, "50000.0000", "0.0000", "50000.0000")
	assertLine(t, fx.Lines[1], itemAcct, "0.0000", "50000.0000", "50000.0000")
	assertJournalBalanced(t, fx)

	ou := plan.OpenItemUpdates[0]
	if ou.Status != "PartiallyCleared" ||
		platform.FormatNumeric(ou.RemainingAmount, 4) != "50.0000" ||
		platform.FormatNumeric(ou.RemainingFunctionalAmount, 4) != "750000.0000" {
		t.Errorf("unexpected open item update: %+v", ou)
	}
	cp := plan.ClearingDocs[0].Params
	if platform.FormatNumeric(cp.ClearingAmount, 4) != "50.0000" ||
		platform.FormatNumeric(cp.FunctionalAmount, 4) != "750000.0000" ||
		platform.FormatNumeric(cp.RemainingAmount, 4) != "50.0000" ||
		platform.FormatNumeric(cp.FxGainLossAmount, 4) != "-50000.0000" ||
		plan.ClearingDocs[0].FXJournalIndex != 1 {
		t.Errorf("unexpected clearing doc: %+v", plan.ClearingDocs[0])
	}
}

func TestPaymentSettledARIncomingSkontoFXGain(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	item := openItemForPayment(t, org, acctARControl, "AR", "Debit", "SI-AR-1", "200.0000", "3200000.0000", "16000", 6)
	item.SourceDocumentID = &docID
	st := &fakeConsumerStore{openItems: map[string]gldb.GlOpenItem{"AR|" + docID.String() + "|Debit": item}}
	customGrant, customGain := uuid.New(), uuid.New()
	res := &fakeResolver{accounts: map[string]uuid.UUID{"SKV": customGrant, "FXG": customGain}}
	c := NewHandler(st)
	c.resolver = res
	bankGL := uuid.New()
	payload := map[string]any{
		"paymentNo":    "PAY-AR-1",
		"paymentType":  "Incoming",
		"amount":       "190.0000",
		"exchangeRate": "16500",
		"currencyCode": "USD",
		"paymentDate":  "2026-03-22",
		"glAccountId":  bankGL.String(),
		"allocations": []map[string]any{{
			"invoiceId":       docID.String(),
			"invoiceType":     "AR",
			"allocatedAmount": "190.0000",
			"discountAmount":  "10.0000",
		}},
	}
	if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "treasury.payment.settled", payload)); err != nil {
		t.Fatalf("handle AR skonto payment: %v", err)
	}
	if !doesCall(res.calls, "SKV") || !doesCall(res.calls, "FXG") {
		t.Fatalf("resolver calls = %v, want SKV and FXG", res.calls)
	}
	if len(st.plans) != 1 || len(st.plans[0].Journals) != 2 {
		t.Fatalf("unexpected plan journals: %d", len(st.plans))
	}
	plan := st.plans[0]
	main := plan.Journals[0]
	if len(main.Lines) != 3 {
		t.Fatalf("main lines = %d, want 3", len(main.Lines))
	}
	assertLine(t, main.Lines[0], bankGL, "190.0000", "0.0000", "3135000.0000")
	assertLine(t, main.Lines[1], customGrant, "10.0000", "0.0000", "165000.0000")
	assertLine(t, main.Lines[2], acctARControl, "0.0000", "200.0000", "3300000.0000")
	assertJournalBalanced(t, main)

	fx := plan.Journals[1]
	if len(fx.Lines) != 2 {
		t.Fatalf("fx lines = %d, want 2", len(fx.Lines))
	}
	assertLine(t, fx.Lines[0], acctARControl, "100000.0000", "0.0000", "100000.0000")
	assertLine(t, fx.Lines[1], customGain, "0.0000", "100000.0000", "100000.0000")
	assertJournalBalanced(t, fx)

	ou := plan.OpenItemUpdates[0]
	if ou.Status != "Cleared" ||
		platform.FormatNumeric(ou.RemainingAmount, 4) != "0.0000" ||
		platform.FormatNumeric(ou.RemainingFunctionalAmount, 4) != "0.0000" {
		t.Errorf("unexpected AR open item update: %+v", ou)
	}
	cp := plan.ClearingDocs[0].Params
	if cp.ClearingType != "PAYMENT" ||
		platform.FormatNumeric(cp.ClearingAmount, 4) != "200.0000" ||
		platform.FormatNumeric(cp.DiscountAmount, 4) != "10.0000" ||
		platform.FormatNumeric(cp.FunctionalAmount, 4) != "3200000.0000" ||
		platform.FormatNumeric(cp.FxGainLossAmount, 4) != "100000.0000" ||
		plan.ClearingDocs[0].FXJournalIndex != 1 {
		t.Errorf("unexpected AR clearing doc: %+v", plan.ClearingDocs[0])
	}
}

func TestPaymentSettledResidualClearingUsesExactRemainingFunctional(t *testing.T) {
	org := uuid.New()
	item := openItemForPayment(t, org, acctAPControl, "AP", "Credit", "PI-ROUND", "3.0000", "10.0000", "3.33333333", 8)
	st := &fakeConsumerStore{openItems: map[string]gldb.GlOpenItem{"AP|PI-ROUND|Credit": item}}
	customLoss := uuid.New()
	res := &fakeResolver{accounts: map[string]uuid.UUID{"FXL": customLoss}}
	c := NewHandler(st)
	c.resolver = res

	firstPayload := map[string]any{
		"paymentNo":    "PAY-ROUND-1",
		"paymentType":  "Outgoing",
		"amount":       "1.0000",
		"exchangeRate": "3.33333333",
		"currencyCode": "USD",
		"paymentDate":  "2026-03-23",
		"allocations": []map[string]any{{
			"invoiceId":       "PI-ROUND",
			"invoiceType":     "AP",
			"allocatedAmount": "1.0000",
		}},
	}
	if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "treasury.payment.settled", firstPayload)); err != nil {
		t.Fatalf("handle first partial payment: %v", err)
	}
	if len(st.plans) != 1 || len(st.plans[0].Journals) != 1 {
		t.Fatalf("first payment should have one journal, plans=%d", len(st.plans))
	}
	firstUpdate := st.plans[0].OpenItemUpdates[0]
	if firstUpdate.Status != "PartiallyCleared" ||
		platform.FormatNumeric(firstUpdate.RemainingAmount, 4) != "2.0000" ||
		platform.FormatNumeric(firstUpdate.RemainingFunctionalAmount, 4) != "6.6667" {
		t.Fatalf("unexpected first update: %+v", firstUpdate)
	}
	firstCP := st.plans[0].ClearingDocs[0].Params
	if platform.FormatNumeric(firstCP.ClearingAmount, 4) != "1.0000" ||
		platform.FormatNumeric(firstCP.FunctionalAmount, 4) != "3.3333" ||
		platform.FormatNumeric(firstCP.RemainingAmount, 4) != "2.0000" ||
		platform.FormatNumeric(firstCP.FxGainLossAmount, 4) != "0.0000" {
		t.Fatalf("unexpected first clearing doc: %+v", firstCP)
	}

	item.RemainingAmount = firstUpdate.RemainingAmount
	item.RemainingFunctionalAmount = firstUpdate.RemainingFunctionalAmount
	item.Status = firstUpdate.Status
	item.RowVersion++
	st.openItems["AP|PI-ROUND|Credit"] = item

	secondPayload := map[string]any{
		"paymentNo":    "PAY-ROUND-2",
		"paymentType":  "Outgoing",
		"amount":       "2.0000",
		"exchangeRate": "3.3334",
		"currencyCode": "USD",
		"paymentDate":  "2026-03-24",
		"allocations": []map[string]any{{
			"invoiceId":       "PI-ROUND",
			"invoiceType":     "AP",
			"allocatedAmount": "2.0000",
		}},
	}
	if err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "treasury.payment.settled", secondPayload)); err != nil {
		t.Fatalf("handle residual payment: %v", err)
	}
	if len(st.plans) != 2 || len(st.plans[1].Journals) != 2 {
		t.Fatalf("second payment should have main + FX journal, plans=%d", len(st.plans))
	}
	second := st.plans[1]
	secondUpdate := second.OpenItemUpdates[0]
	if secondUpdate.Status != "Cleared" ||
		platform.FormatNumeric(secondUpdate.RemainingAmount, 4) != "0.0000" ||
		platform.FormatNumeric(secondUpdate.RemainingFunctionalAmount, 4) != "0.0000" {
		t.Fatalf("unexpected residual update: %+v", secondUpdate)
	}
	secondCP := second.ClearingDocs[0].Params
	if platform.FormatNumeric(secondCP.FunctionalAmount, 4) != "6.6667" ||
		platform.FormatNumeric(secondCP.FxGainLossAmount, 4) != "-0.0001" ||
		second.ClearingDocs[0].FXJournalIndex != 1 {
		t.Fatalf("unexpected residual clearing doc: %+v", second.ClearingDocs[0])
	}
	fx := second.Journals[1]
	assertLine(t, fx.Lines[0], customLoss, "0.0001", "0.0000", "0.0001")
	assertLine(t, fx.Lines[1], acctAPControl, "0.0000", "0.0001", "0.0001")
}

func TestPaymentSettledRejectsOverClearAsPoison(t *testing.T) {
	org := uuid.New()
	item := openItemForPayment(t, org, acctAPControl, "AP", "Credit", "PI-OVER", "100.0000", "1500000.0000", "15000", 4)
	cases := []struct {
		name    string
		payload map[string]any
	}{
		{
			name: "gross exceeds open item remaining",
			payload: map[string]any{
				"paymentNo":    "PAY-OVER-1",
				"paymentType":  "Outgoing",
				"amount":       "100.0000",
				"currencyCode": "USD",
				"allocations": []map[string]any{{
					"invoiceId":       "PI-OVER",
					"invoiceType":     "AP",
					"allocatedAmount": "90.0000",
					"discountAmount":  "20.0000",
				}},
			},
		},
		{
			name: "allocated total exceeds payment amount",
			payload: map[string]any{
				"paymentNo":    "PAY-OVER-2",
				"paymentType":  "Outgoing",
				"amount":       "50.0000",
				"currencyCode": "USD",
				"allocations": []map[string]any{{
					"invoiceId":       "PI-OVER",
					"invoiceType":     "AP",
					"allocatedAmount": "60.0000",
				}},
			},
		},
		{
			name: "negative discount",
			payload: map[string]any{
				"paymentNo":    "PAY-OVER-3",
				"paymentType":  "Outgoing",
				"amount":       "50.0000",
				"currencyCode": "USD",
				"allocations": []map[string]any{{
					"invoiceId":       "PI-OVER",
					"invoiceType":     "AP",
					"allocatedAmount": "50.0000",
					"discountAmount":  "-1.0000",
				}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := &fakeConsumerStore{openItems: map[string]gldb.GlOpenItem{"AP|PI-OVER|Credit": item}}
			c := NewHandler(st)
			err := c.handle(context.Background(), testEnvelope(t, org, uuid.New(), "treasury.payment.settled", tc.payload))
			var poison eventbus.ErrPoison
			if !errors.As(err, &poison) {
				t.Fatalf("error = %v, want ErrPoison", err)
			}
			if len(st.plans) != 0 {
				t.Fatalf("expected no posted plan for rejected payment")
			}
		})
	}
}
