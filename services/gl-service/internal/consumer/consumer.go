// Package consumer is gl-service's Kafka ingest (SDD BAB 6.5): the "muara -> GL"
// convergence (SAD 5.4.1 / Saga INT-001..003), settlement posting, GR/IR and
// open-item clearing, realized FX/Skonto, and fiscal period status sync.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var Topics = []string{
	eventbus.TopicFor("ar.invoice.issued"),              // INT-001
	eventbus.TopicFor("ap.invoice.recorded"),            // INT-002
	eventbus.TopicFor("procurement.goods.received"),     // GR/IR (Wave 6.2)
	eventbus.TopicFor("inventory.goods.issued"),         // INT-001 (COGS)
	eventbus.TopicFor("payroll.run.completed"),          // INT-003
	eventbus.TopicFor("fixedasset.asset.acquired"),      // Fixed Asset Capitalization
	eventbus.TopicFor("fixedasset.depreciation.posted"), // Fixed Asset Depreciation
	eventbus.TopicFor("fixedasset.asset.disposed"),      // Fixed Asset Disposal
	eventbus.TopicFor("treasury.payment.settled"),       // Cash/Bank Payment Settlement
	eventbus.TopicFor("coa.period.updated"),             // Fiscal Period Status Sync
	eventbus.TopicFor("financialclose.period.closed"),   // Financial Close Sync
	eventbus.TopicFor("financialclose.period.locked"),   // Financial Close Sync
	eventbus.TopicFor("financialclose.period.reopened"), // Financial Close Sync
}

func envUUID(key string, fallback uuid.UUID) uuid.UUID {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		if parsed, err := uuid.Parse(raw); err == nil && parsed != uuid.Nil {
			return parsed
		}
	}
	return fallback
}

var (
	sysActor          = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	glFinOrg          = envUUID("GL_AUTO_FIN_ORG_ID", uuid.MustParse("10000000-0000-0000-0000-000000000001"))
	glLedger          = envUUID("GL_AUTO_LEDGER_ID", uuid.MustParse("10000000-0000-0000-0000-000000000002"))
	glPeriod          = envUUID("GL_AUTO_PERIOD_ID", uuid.MustParse("10000000-0000-0000-0000-000000000003"))
	acctARControl     = envUUID("GL_ACCT_AR_CONTROL", uuid.MustParse("10000000-0000-0000-0000-0000000000f1"))
	acctRevenue       = envUUID("GL_ACCT_REVENUE", uuid.MustParse("10000000-0000-0000-0000-0000000000f2"))
	acctExpense       = envUUID("GL_ACCT_EXPENSE", uuid.MustParse("10000000-0000-0000-0000-0000000000f3"))
	acctAPControl     = envUUID("GL_ACCT_AP_CONTROL", uuid.MustParse("10000000-0000-0000-0000-0000000000f4"))
	acctCOGS          = envUUID("GL_ACCT_COGS", uuid.MustParse("10000000-0000-0000-0000-0000000000f5"))
	acctInventory     = envUUID("GL_ACCT_INVENTORY", uuid.MustParse("10000000-0000-0000-0000-0000000000f6"))
	acctPayrollExp    = envUUID("GL_ACCT_PAYROLL_EXP", uuid.MustParse("10000000-0000-0000-0000-0000000000f7"))
	acctPayrollPayab  = envUUID("GL_ACCT_PAYROLL_PAYABLE", uuid.MustParse("10000000-0000-0000-0000-0000000000f8"))
	acctFixedAsset    = envUUID("GL_ACCT_FIXED_ASSET", uuid.MustParse("10000000-0000-0000-0000-0000000000f9"))
	acctAccumDep      = envUUID("GL_ACCT_ACCUM_DEP", uuid.MustParse("10000000-0000-0000-0000-0000000000fa"))
	acctDepExpense    = envUUID("GL_ACCT_DEP_EXPENSE", uuid.MustParse("10000000-0000-0000-0000-0000000000fb"))
	acctCashClear     = envUUID("GL_ACCT_CASH_CLEAR", uuid.MustParse("10000000-0000-0000-0000-0000000000fc"))
	acctGRIR          = envUUID("GL_ACCT_GR_IR_CLEARING", uuid.MustParse("10000000-0000-0000-0000-0000000000d1"))
	acctPriceDiff     = envUUID("GL_ACCT_PRICE_DIFFERENCE", uuid.MustParse("10000000-0000-0000-0000-0000000000d2"))
	acctFXGain        = envUUID("GL_ACCT_FX_GAIN", uuid.MustParse("10000000-0000-0000-0000-0000000000d3"))
	acctFXLoss        = envUUID("GL_ACCT_FX_LOSS", uuid.MustParse("10000000-0000-0000-0000-0000000000d4"))
	acctDiscountRecv  = envUUID("GL_ACCT_CASH_DISCOUNT_RECEIVED", uuid.MustParse("10000000-0000-0000-0000-0000000000d5"))
	acctDiscountGrant = envUUID("GL_ACCT_CASH_DISCOUNT_GRANTED", uuid.MustParse("10000000-0000-0000-0000-0000000000d6"))
)

type paymentAllocation struct {
	InvoiceID         string `json:"invoiceId"`
	TargetDocumentRef string `json:"targetDocumentRef"`
	InvoiceType       string `json:"invoiceType"`
	AllocatedAmount   string `json:"allocatedAmount"`
	DiscountAmount    string `json:"discountAmount"`
}

type srcPayload struct {
	InvoiceNo        string              `json:"invoiceNo"`
	InvoiceID        string              `json:"invoiceId"`
	VendorID         string              `json:"vendorId"`
	CustomerID       string              `json:"customerId"`
	RunNo            string              `json:"runNo"`
	AssetNo          string              `json:"assetNo"`
	PaymentID        string              `json:"paymentId"`
	PaymentNo        string              `json:"paymentNo"`
	PaymentType      string              `json:"paymentType"`
	Reference        string              `json:"reference"`
	InvoiceDate      string              `json:"invoiceDate"`
	DueDate          string              `json:"dueDate"`
	PaymentDate      string              `json:"paymentDate"`
	CurrencyCode     string              `json:"currencyCode"`
	ExchangeRate     string              `json:"exchangeRate"`
	TotalAmount      string              `json:"totalAmount"`
	Amount           string              `json:"amount"`
	CogsAmount       string              `json:"cogsAmount"`
	NetBookValue     string              `json:"netBookValue"`
	AcquisitionCost  string              `json:"acquisitionCost"`
	ProceedsAmount   string              `json:"proceedsAmount"`
	AssetAccountID   string              `json:"assetAccountId"`
	ExpenseAccountID string              `json:"expenseAccountId"`
	AccumAccountID   string              `json:"accumAccountId"`
	GlAccountID      string              `json:"glAccountId"`
	FiscalPeriodID   string              `json:"fiscalPeriodId"`
	PeriodID         string              `json:"periodId"`
	Status           string              `json:"status"`
	GoodsReceiptRef  string              `json:"goodsReceiptRef"`
	PurchaseOrderRef string              `json:"purchaseOrderRef"`
	GrID             string              `json:"grId"`
	GrNo             string              `json:"grNo"`
	PoNo             string              `json:"poNo"`
	ExternalRef      string              `json:"externalRef"`
	Allocations      []paymentAllocation `json:"allocations"`
}

// Store abstracts GL consumer persistence for unit tests.
type Store interface {
	ConsumeAndPost(ctx context.Context, scope []uuid.UUID, mark gldb.MarkEventProcessedParams, entry gldb.CreateJournalEntryParams, lines []gldb.CreateJournalLineParams, srcEventType, srcDocRef string) (bool, error)
	ConsumePeriodStatus(ctx context.Context, scope []uuid.UUID, mark gldb.MarkEventProcessedParams, up gldb.UpsertFiscalPeriodStatusParams) (bool, error)
	ConsumeAndPostPlan(ctx context.Context, scope []uuid.UUID, plan repository.PostPlan) (bool, error)
	GetGRIRClearingState(ctx context.Context, scope []uuid.UUID, orgID uuid.UUID, grRef string) (repository.GRIRState, bool, error)
	GetOpenItemForClearing(ctx context.Context, scope []uuid.UUID, orgID uuid.UUID, module, ref, side string) (gldb.GlOpenItem, bool, error)
}

type Consumer struct {
	repo     Store
	resolver AccountResolver
	c        *eventbus.Consumer
}

func New(repo Store, brokers []string) *Consumer {
	return &Consumer{repo: repo, resolver: resolverFromEnv(), c: eventbus.NewConsumer(brokers, "gl-service", Topics)}
}

func NewHandler(repo Store) *Consumer {
	return &Consumer{repo: repo, resolver: resolverFromEnv()}
}

func (x *Consumer) Run(ctx context.Context) error { return x.c.Run(ctx, x.handle) }
func (x *Consumer) Close() error                  { return x.c.Close() }

func (x *Consumer) handle(ctx context.Context, env eventbus.Envelope) error {
	org, err := uuid.Parse(env.OrganizationID)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid organizationId %q: %w", env.OrganizationID, err)}
	}
	eventID, err := uuid.Parse(env.EventID)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid eventId %q: %w", env.EventID, err)}
	}
	corr, err := uuid.Parse(env.CorrelationID)
	if err != nil {
		corr = eventID
	}

	var p srcPayload
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return eventbus.ErrPoison{Err: fmt.Errorf("malformed data payload: %w", err)}
		}
	}

	if targetStatus, isPeriodEvent := resolvePeriodStatus(env.EventType, p.Status); isPeriodEvent {
		rawPeriodID := firstNonEmpty(p.PeriodID, p.FiscalPeriodID, env.AggregateID)
		periodID, perr := uuid.Parse(strings.TrimSpace(rawPeriodID))
		if perr != nil || periodID == uuid.Nil {
			return eventbus.ErrPoison{Err: fmt.Errorf("invalid periodId %q", rawPeriodID)}
		}
		_, err := x.repo.ConsumePeriodStatus(ctx, []uuid.UUID{org},
			gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType},
			gldb.UpsertFiscalPeriodStatusParams{
				OrganizationID: org,
				PeriodID:       periodID,
				Status:         targetStatus,
			})
		return err
	}

	switch env.EventType {
	case "procurement.goods.received":
		return x.handleGoodsReceived(ctx, env, org, eventID, corr, p)
	case "ap.invoice.recorded":
		return x.handleAPInvoice(ctx, env, org, eventID, corr, p)
	case "ar.invoice.issued":
		return x.handleARInvoice(ctx, env, org, eventID, corr, p)
	case "treasury.payment.settled":
		return x.handlePaymentSettled(ctx, env, org, eventID, corr, p)
	}

	debitAcct, creditAcct, ok := resolveAccounts(env.EventType)
	if !ok {
		return nil
	}

	pd := parseDate(firstNonEmpty(p.InvoiceDate, p.PaymentDate))
	if !pd.Valid {
		t := env.OccurredAt
		if t.IsZero() {
			t = time.Now().UTC()
		}
		pd = pgtype.Date{Time: t, Valid: true}
	}

	var amtRaw string
	switch env.EventType {
	case "inventory.goods.issued":
		amtRaw = firstNonEmpty(p.CogsAmount, p.TotalAmount, p.Amount, "0")
	case "fixedasset.asset.disposed":
		amtRaw = firstNonEmpty(p.NetBookValue, p.AcquisitionCost, p.TotalAmount, p.Amount, p.ProceedsAmount, "0")
	default:
		amtRaw = firstNonEmpty(p.TotalAmount, p.Amount, p.NetBookValue, "0")
	}

	amtNum, err := platform.ParseNumeric(amtRaw)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid subledger amount %q: %w", amtRaw, err)}
	}
	amtRat := platform.NumericToRat(amtNum)
	if amtRat == nil || amtRat.Sign() < 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("subledger amount must be > 0, got %q", amtRaw)}
	}
	if amtRat.Sign() == 0 {
		if env.EventType == "inventory.goods.issued" || env.EventType == "fixedasset.asset.disposed" {
			// Zero-cost goods issue or fully depreciated zero-proceeds disposal requires no GL monetary entry.
			return nil
		}
		return eventbus.ErrPoison{Err: fmt.Errorf("subledger amount must be > 0, got %q", amtRaw)}
	}

	switch env.EventType {
	case "fixedasset.asset.acquired":
		if u, e := uuid.Parse(strings.TrimSpace(p.AssetAccountID)); e == nil && u != uuid.Nil {
			debitAcct = u
		}
	case "fixedasset.depreciation.posted":
		if u, e := uuid.Parse(strings.TrimSpace(p.ExpenseAccountID)); e == nil && u != uuid.Nil {
			debitAcct = u
		}
		if u, e := uuid.Parse(strings.TrimSpace(p.AccumAccountID)); e == nil && u != uuid.Nil {
			creditAcct = u
		}
	case "fixedasset.asset.disposed":
		if u, e := uuid.Parse(strings.TrimSpace(p.AssetAccountID)); e == nil && u != uuid.Nil {
			creditAcct = u
		}
		if u, e := uuid.Parse(strings.TrimSpace(p.AccumAccountID)); e == nil && u != uuid.Nil {
			debitAcct = u
		}
	}

	periodID := glPeriod
	if u, e := uuid.Parse(strings.TrimSpace(p.FiscalPeriodID)); e == nil && u != uuid.Nil {
		periodID = u
	}
	zeroNum := zeroNumeric()
	exRate, err := platform.ParseOptionalNumeric(firstNonEmpty(p.ExchangeRate, "1.00000000"))
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid exchangeRate %q: %w", p.ExchangeRate, err)}
	}
	exRateRat := platform.NumericToRat(exRate)
	if exRateRat == nil || exRateRat.Sign() <= 0 {
		exRate, _ = platform.ParseNumeric("1.00000000")
		exRateRat = big.NewRat(1, 1)
	}
	fnRat := new(big.Rat).Mul(amtRat, exRateRat)
	fnNum, err := platform.RatToNumeric(fnRat, 4)
	if err != nil {
		fnNum = amtNum
	}

	src := firstNonEmpty(p.InvoiceNo, p.RunNo, p.PaymentNo, p.Reference, p.AssetNo, env.AggregateID)
	journalNo := "AUTO-" + src
	if len(journalNo) > 50 {
		journalNo = journalNo[:50]
	}

	srcModule := sourceModule(env.EventType)
	entry := gldb.CreateJournalEntryParams{
		OrganizationID:          org,
		JournalNo:               journalNo,
		FinancialOrganizationID: glFinOrg,
		LedgerID:                glLedger,
		FiscalPeriodID:          periodID,
		PostingDate:             pd,
		JournalSource:           "SubLedger",
		SourceModule:            &srcModule,
		SourceDocumentRef:       &src,
		CurrencyCode:            parseCurrencyCode(p.CurrencyCode),
		ExchangeRate:            exRate,
		CorrelationID:           corr,
		CreatedBy:               sysActor,
	}
	lines := []gldb.CreateJournalLineParams{
		{OrganizationID: org, LineNo: 1, AccountID: debitAcct, DebitAmount: amtNum, CreditAmount: zeroNum, FunctionalAmount: fnNum, CreatedBy: sysActor},
		{OrganizationID: org, LineNo: 2, AccountID: creditAcct, DebitAmount: zeroNum, CreditAmount: amtNum, FunctionalAmount: fnNum, CreatedBy: sysActor},
	}
	_, err = x.repo.ConsumeAndPost(ctx, []uuid.UUID{org},
		gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType}, entry, lines, env.EventType, src)
	return err
}

// ---- shared parsing / journal helpers --------------------------------------

func zeroNumeric() pgtype.Numeric {
	n, _ := platform.ParseNumeric("0")
	return n
}

func oneNumeric() pgtype.Numeric {
	n, _ := platform.ParseNumeric("1")
	return n
}

func ratToNumeric(r *big.Rat) pgtype.Numeric {
	n, err := platform.RatToNumeric(r, 4)
	if err != nil {
		return zeroNumeric()
	}
	return n
}

func quantize4(r *big.Rat) (*big.Rat, pgtype.Numeric) {
	n := ratToNumeric(r)
	return platform.NumericToRat(n), n
}

func parseRateStrict(raw string) (pgtype.Numeric, *big.Rat, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = "1"
	}
	n, err := platform.ParseNumeric(s)
	if err != nil {
		return pgtype.Numeric{}, nil, fmt.Errorf("invalid exchangeRate %q", raw)
	}
	r := platform.NumericToRat(n)
	if r == nil || r.Sign() <= 0 {
		return pgtype.Numeric{}, nil, fmt.Errorf("exchangeRate harus > 0")
	}
	return n, r, nil
}

func parseCurrencyCode(raw string) string {
	c := strings.ToUpper(strings.TrimSpace(raw))
	if len(c) != 3 {
		return "IDR"
	}
	return c
}

func periodFromPayload(p srcPayload) uuid.UUID {
	if u, err := uuid.Parse(strings.TrimSpace(p.FiscalPeriodID)); err == nil && u != uuid.Nil {
		return u
	}
	return glPeriod
}

func parsePostingDate(raw string, env eventbus.Envelope) pgtype.Date {
	if d := parseDate(raw); d.Valid {
		return d
	}
	t := env.OccurredAt
	if t.IsZero() {
		t = time.Now().UTC()
	}
	return pgtype.Date{Time: t.UTC(), Valid: true}
}

func optionalUUID(raw string) *uuid.UUID {
	u, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || u == uuid.Nil {
		return nil
	}
	return &u
}

func optionalString(raw string) *string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	return &s
}

func sourceModule(eventType string) string {
	return strings.ToUpper(strings.SplitN(eventType, ".", 2)[0])
}

func journalNoFor(prefix, src string) string {
	s := prefix + src
	if len(s) > 50 {
		s = s[:50]
	}
	return s
}

func newJournalEntry(org uuid.UUID, journalNo, module, src string, pd pgtype.Date, periodID uuid.UUID, ccy string, rate pgtype.Numeric, corr uuid.UUID) gldb.CreateJournalEntryParams {
	mod := strings.ToUpper(strings.TrimSpace(module))
	srcRef := src
	return gldb.CreateJournalEntryParams{
		OrganizationID:          org,
		JournalNo:               journalNo,
		FinancialOrganizationID: glFinOrg,
		LedgerID:                glLedger,
		FiscalPeriodID:          periodID,
		PostingDate:             pd,
		JournalSource:           "SubLedger",
		SourceModule:            &mod,
		SourceDocumentRef:       &srcRef,
		CurrencyCode:            ccy,
		ExchangeRate:            rate,
		CorrelationID:           corr,
		CreatedBy:               sysActor,
	}
}

func newFXJournal(org uuid.UUID, src string, pd pgtype.Date, periodID, corr uuid.UUID) gldb.CreateJournalEntryParams {
	return newJournalEntry(org, journalNoFor("FX-", src), "GL", src, pd, periodID, "IDR", oneNumeric(), corr)
}

func debitLine(lineNo int32, org, account uuid.UUID, amt pgtype.Numeric) gldb.CreateJournalLineParams {
	return gldb.CreateJournalLineParams{
		OrganizationID: org,
		LineNo:         lineNo,
		AccountID:      account,
		DebitAmount:    amt,
		CreditAmount:   zeroNumeric(),
		CreatedBy:      sysActor,
	}
}

func creditLine(lineNo int32, org, account uuid.UUID, amt pgtype.Numeric) gldb.CreateJournalLineParams {
	return gldb.CreateJournalLineParams{
		OrganizationID: org,
		LineNo:         lineNo,
		AccountID:      account,
		DebitAmount:    zeroNumeric(),
		CreditAmount:   amt,
		CreatedBy:      sysActor,
	}
}

func lineAmountRat(l gldb.CreateJournalLineParams) *big.Rat {
	if dr := platform.NumericToRat(l.DebitAmount); dr.Sign() > 0 {
		return dr
	}
	return platform.NumericToRat(l.CreditAmount)
}

func setFunctional(lines []gldb.CreateJournalLineParams, rate *big.Rat) {
	for i := range lines {
		amt := lineAmountRat(lines[i])
		lines[i].FunctionalAmount = ratToNumeric(new(big.Rat).Mul(amt, rate))
	}
}

// balanceFunctional rounds each line's functional amount and adjusts plugIdx
// (on its debit/credit side) by the rounding residual so functional columns balance.
func balanceFunctional(lines []gldb.CreateJournalLineParams, rate *big.Rat, plugIdx int) error {
	setFunctional(lines, rate)
	if plugIdx < 0 || plugIdx >= len(lines) {
		return fmt.Errorf("invalid functional plug line %d", plugIdx)
	}
	sumDr := new(big.Rat)
	sumCr := new(big.Rat)
	for _, l := range lines {
		fn := platform.NumericToRat(l.FunctionalAmount)
		if platform.NumericToRat(l.DebitAmount).Sign() > 0 {
			sumDr.Add(sumDr, fn)
		} else {
			sumCr.Add(sumCr, fn)
		}
	}
	diff := new(big.Rat).Sub(sumDr, sumCr)
	if diff.Sign() == 0 {
		return nil
	}
	plug := &lines[plugIdx]
	plugDebit := platform.NumericToRat(plug.DebitAmount).Sign() > 0
	adjust := func(l *gldb.CreateJournalLineParams) *big.Rat {
		fn := platform.NumericToRat(l.FunctionalAmount)
		if plugDebit {
			return new(big.Rat).Sub(fn, diff)
		}
		return new(big.Rat).Add(fn, diff)
	}
	adjusted := adjust(plug)
	if adjusted.Sign() < 0 {
		idx := -1
		maxFn := big.NewRat(-1, 1)
		for i := range lines {
			isDebit := platform.NumericToRat(lines[i].DebitAmount).Sign() > 0
			if isDebit != plugDebit {
				continue
			}
			fn := platform.NumericToRat(lines[i].FunctionalAmount)
			if fn.Cmp(maxFn) > 0 {
				idx, maxFn = i, fn
			}
		}
		if idx < 0 {
			return fmt.Errorf("functional rounding underflow")
		}
		plug = &lines[idx]
		adjusted = adjust(plug)
		if adjusted.Sign() < 0 {
			return fmt.Errorf("functional rounding underflow")
		}
	}
	plug.FunctionalAmount = ratToNumeric(adjusted)
	return nil
}

func (x *Consumer) account(ctx context.Context, org uuid.UUID, key string, fallback uuid.UUID) (uuid.UUID, error) {
	if x.resolver == nil {
		return fallback, nil
	}
	id, ok, err := x.resolver.Resolve(ctx, org, key)
	if err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return fallback, nil
	}
	return id, nil
}

// ---- procurement.goods.received -> GR/IR ----------------------------------

func (x *Consumer) handleGoodsReceived(ctx context.Context, env eventbus.Envelope, org, eventID, corr uuid.UUID, p srcPayload) error {
	scope := []uuid.UUID{org}
	billOrg := org
	grRef := firstNonEmpty(strings.TrimSpace(p.GrNo), strings.TrimSpace(p.PoNo), strings.TrimSpace(env.AggregateID))
	if grRef == "" {
		return eventbus.ErrPoison{Err: fmt.Errorf("missing grNo/poNo")}
	}
	amtRaw := firstNonEmpty(p.Amount, p.TotalAmount)
	if strings.TrimSpace(amtRaw) == "" {
		return eventbus.ErrPoison{Err: fmt.Errorf("missing goods receipt amount")}
	}
	amtNum, err := platform.ParseNumeric(amtRaw)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid amount %q: %w", amtRaw, err)}
	}
	amtRat := platform.NumericToRat(amtNum)
	if amtRat.Sign() <= 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("goods receipt amount must be > 0, got %q", amtRaw)}
	}
	rateNum, rateRat, err := parseRateStrict(p.ExchangeRate)
	if err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	ccy := parseCurrencyCode(p.CurrencyCode)
	pd := parsePostingDate("", env)
	periodID := periodFromPayload(p)
	invAcct, err := x.account(ctx, billOrg, "BSX", acctInventory)
	if err != nil {
		return err
	}
	grirAcct, err := x.account(ctx, billOrg, "WRX", acctGRIR)
	if err != nil {
		return err
	}
	lines := []gldb.CreateJournalLineParams{
		debitLine(1, billOrg, invAcct, amtNum),
		creditLine(2, billOrg, grirAcct, amtNum),
	}
	if err := balanceFunctional(lines, rateRat, 1); err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	entry := newJournalEntry(billOrg, journalNoFor("AUTO-", grRef), sourceModule(env.EventType), grRef, pd, periodID, ccy, rateNum, corr)
	grID := optionalUUID(p.GrID)
	vendorID := optionalUUID(p.VendorID)
	poRef := optionalString(p.PoNo)
	zero := zeroNumeric()
	fn := lines[1].FunctionalAmount
	plan := repository.PostPlan{
		Mark: gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType},
		Journals: []repository.JournalSpec{{
			Entry: entry, Lines: lines, SourceEventType: env.EventType, SourceDocRef: grRef,
		}},
		GRIRCreates: []repository.GRIRCreate{{
			Params: gldb.CreateGRIRClearingParams{
				OrganizationID:  org,
				GoodsReceiptID:  grID,
				GoodsReceiptRef: grRef,
				PoRef:           poRef,
				VendorID:        vendorID,
				CurrencyCode:    ccy,
				ExchangeRate:    rateNum,
				ReceiptAmount:   amtNum,
				ClearedAmount:   zero,
				RemainingAmount: amtNum,
				ReceiptDate:     pd,
				Status:          "Open",
				CreatedBy:       sysActor,
			},
			JournalIndex: 0,
		}},
		OpenItemCreates: []repository.OpenItemCreate{{
			Params: gldb.CreateOpenItemParams{
				OrganizationID:            org,
				AccountID:                 grirAcct,
				SourceModule:              "GRIR",
				SourceDocumentID:          grID,
				SourceDocumentRef:         grRef,
				Side:                      "Credit",
				CurrencyCode:              ccy,
				ExchangeRate:              rateNum,
				OriginalAmount:            amtNum,
				RemainingAmount:           amtNum,
				OriginalFunctionalAmount:  fn,
				RemainingFunctionalAmount: fn,
				BusinessPartnerID:         vendorID,
				Status:                    "Open",
				CreatedBy:                 sysActor,
			},
			JournalIndex: 0,
			LineNo:       2,
		}},
	}
	_, err = x.repo.ConsumeAndPostPlan(ctx, scope, plan)
	return err
}

// ---- ap.invoice.recorded -> GR/IR clearing or legacy AP --------------------

func (x *Consumer) handleAPInvoice(ctx context.Context, env eventbus.Envelope, org, eventID, corr uuid.UUID, p srcPayload) error {
	scope := []uuid.UUID{org}
	amtRaw := firstNonEmpty(p.TotalAmount, p.Amount, "0")
	invNum, err := platform.ParseNumeric(amtRaw)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid subledger amount %q: %w", amtRaw, err)}
	}
	invRat := platform.NumericToRat(invNum)
	if invRat.Sign() <= 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("subledger amount must be > 0, got %q", amtRaw)}
	}
	src := firstNonEmpty(p.InvoiceNo, p.Reference, env.AggregateID)
	if strings.TrimSpace(src) == "" {
		return eventbus.ErrPoison{Err: fmt.Errorf("missing invoiceNo")}
	}
	ccy := parseCurrencyCode(p.CurrencyCode)
	rateNum, rateRat, err := parseRateStrict(p.ExchangeRate)
	if err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	pd := parsePostingDate(p.InvoiceDate, env)
	due := pd
	if d, derr := platform.ParseDate(p.DueDate); derr == nil {
		due = d
	}
	periodID := periodFromPayload(p)
	vendorID := optionalUUID(p.VendorID)
	invoiceID := optionalUUID(p.InvoiceID)
	mark := gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType}

	if grRef := strings.TrimSpace(p.GoodsReceiptRef); grRef != "" {
		state, found, err := x.repo.GetGRIRClearingState(ctx, scope, org, grRef)
		if err != nil {
			return err
		}
		if found {
			grRem := platform.NumericToRat(state.Clearing.RemainingAmount)
			oiRem := platform.NumericToRat(state.OpenItem.RemainingAmount)
			available := new(big.Rat).Set(grRem)
			if oiRem.Cmp(available) < 0 {
				available = new(big.Rat).Set(oiRem)
			}
			if available.Sign() > 0 {
				return x.postAPInvoiceAgainstGRIR(ctx, env, org, corr, p, src, ccy, rateNum, rateRat, pd, due, periodID, invNum, invRat, vendorID, invoiceID, mark, grRef, state, available)
			}
		}
	}

	lines := []gldb.CreateJournalLineParams{
		debitLine(1, org, acctExpense, invNum),
		creditLine(2, org, acctAPControl, invNum),
	}
	if err := balanceFunctional(lines, rateRat, 1); err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	entry := newJournalEntry(org, journalNoFor("AUTO-", src), sourceModule(env.EventType), src, pd, periodID, ccy, rateNum, corr)
	fn := lines[1].FunctionalAmount
	plan := repository.PostPlan{
		Mark: mark,
		Journals: []repository.JournalSpec{{
			Entry: entry, Lines: lines, SourceEventType: env.EventType, SourceDocRef: src,
		}},
		OpenItemCreates: []repository.OpenItemCreate{{
			Params: gldb.CreateOpenItemParams{
				OrganizationID:            org,
				AccountID:                 acctAPControl,
				SourceModule:              "AP",
				SourceDocumentID:          invoiceID,
				SourceDocumentRef:         src,
				Side:                      "Credit",
				CurrencyCode:              ccy,
				ExchangeRate:              rateNum,
				OriginalAmount:            invNum,
				RemainingAmount:           invNum,
				OriginalFunctionalAmount:  fn,
				RemainingFunctionalAmount: fn,
				BusinessPartnerID:         vendorID,
				DueDate:                   due,
				Status:                    "Open",
				CreatedBy:                 sysActor,
			},
			JournalIndex: 0,
			LineNo:       2,
		}},
	}
	_, err = x.repo.ConsumeAndPostPlan(ctx, scope, plan)
	return err
}

func (x *Consumer) postAPInvoiceAgainstGRIR(
	ctx context.Context,
	env eventbus.Envelope,
	org, corr uuid.UUID,
	p srcPayload,
	src, ccy string,
	rateNum pgtype.Numeric,
	rateRat *big.Rat,
	pd, due pgtype.Date,
	periodID uuid.UUID,
	invNum pgtype.Numeric,
	invRat *big.Rat,
	vendorID, invoiceID *uuid.UUID,
	mark gldb.MarkEventProcessedParams,
	grRef string,
	state repository.GRIRState,
	available *big.Rat,
) error {
	scope := []uuid.UUID{org}
	cleared, _ := quantize4(available)
	if cleared.Cmp(invRat) > 0 {
		cleared, _ = quantize4(invRat)
	}
	diff := new(big.Rat).Sub(invRat, cleared)
	grirAcct := state.OpenItem.AccountID
	prdAcct := uuid.Nil
	var err error
	if diff.Sign() != 0 {
		prdAcct, err = x.account(ctx, org, "PRD", acctPriceDiff)
		if err != nil {
			return err
		}
	}
	lines := []gldb.CreateJournalLineParams{
		debitLine(1, org, grirAcct, ratToNumeric(cleared)),
	}
	prdIdx := -1
	if diff.Sign() > 0 {
		lines = append(lines, debitLine(2, org, prdAcct, ratToNumeric(diff)))
		prdIdx = 1
	} else if diff.Sign() < 0 {
		lines = append(lines, creditLine(2, org, prdAcct, ratToNumeric(new(big.Rat).Neg(diff))))
		prdIdx = 1
	}
	apLineNo := int32(len(lines) + 1)
	lines = append(lines, creditLine(apLineNo, org, acctAPControl, ratToNumeric(invRat)))
	plug := prdIdx
	if plug < 0 {
		plug = len(lines) - 1
	}
	if err := balanceFunctional(lines, rateRat, plug); err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	grirFn := platform.NumericToRat(lines[0].FunctionalAmount)
	apFn := platform.NumericToRat(lines[len(lines)-1].FunctionalAmount)

	oiRem := platform.NumericToRat(state.OpenItem.RemainingAmount)
	oiRemFn := platform.NumericToRat(state.OpenItem.RemainingFunctionalAmount)
	var fRel *big.Rat
	if cleared.Cmp(oiRem) >= 0 {
		fRel = new(big.Rat).Set(oiRemFn)
	} else {
		f := new(big.Rat).Mul(oiRemFn, cleared)
		f.Quo(f, oiRem)
		fRel, _ = quantize4(f)
		if fRel.Cmp(oiRemFn) > 0 {
			fRel = new(big.Rat).Set(oiRemFn)
		}
	}
	newOIRem := new(big.Rat).Sub(oiRem, cleared)
	newOIRemFn := new(big.Rat).Sub(oiRemFn, fRel)
	oiStatus := "PartiallyCleared"
	if newOIRem.Sign() == 0 {
		oiStatus = "Cleared"
		newOIRem = new(big.Rat)
		newOIRemFn = new(big.Rat)
	}

	grRem := platform.NumericToRat(state.Clearing.RemainingAmount)
	newGRRem := new(big.Rat).Sub(grRem, cleared)
	if newGRRem.Sign() < 0 {
		newGRRem = new(big.Rat)
	}
	grCleared := new(big.Rat).Add(platform.NumericToRat(state.Clearing.ClearedAmount), cleared)
	grStatus := "PartiallyCleared"
	if newGRRem.Sign() == 0 {
		grStatus = "Cleared"
	}

	delta := new(big.Rat).Sub(grirFn, fRel) // >0 loss, <0 gain
	fxGain := new(big.Rat).Neg(delta)
	fxIdx := -1
	var fxJournals []repository.JournalSpec
	if delta.Sign() != 0 {
		var fxLines []gldb.CreateJournalLineParams
		mag := new(big.Rat).Abs(delta)
		if delta.Sign() > 0 {
			fxAcct, aerr := x.account(ctx, org, "FXL", acctFXLoss)
			if aerr != nil {
				return aerr
			}
			fxLines = []gldb.CreateJournalLineParams{
				debitLine(1, org, fxAcct, ratToNumeric(mag)),
				creditLine(2, org, grirAcct, ratToNumeric(mag)),
			}
		} else {
			fxAcct, aerr := x.account(ctx, org, "FXG", acctFXGain)
			if aerr != nil {
				return aerr
			}
			fxLines = []gldb.CreateJournalLineParams{
				debitLine(1, org, grirAcct, ratToNumeric(mag)),
				creditLine(2, org, fxAcct, ratToNumeric(mag)),
			}
		}
		setFunctional(fxLines, big.NewRat(1, 1))
		fxEntry := newFXJournal(org, src, pd, periodID, corr)
		fxJournals = append(fxJournals, repository.JournalSpec{
			Entry: fxEntry, Lines: fxLines, SourceEventType: env.EventType, SourceDocRef: src,
		})
		fxIdx = 1
	}

	entry := newJournalEntry(org, journalNoFor("AUTO-", src), sourceModule(env.EventType), src, pd, periodID, ccy, rateNum, corr)
	journals := []repository.JournalSpec{{
		Entry: entry, Lines: lines, SourceEventType: env.EventType, SourceDocRef: src,
	}}
	journals = append(journals, fxJournals...)

	grID := state.Clearing.ID
	plan := repository.PostPlan{
		Mark:     mark,
		Journals: journals,
		GRIRUpdates: []repository.GRIRUpdate{{
			ID:              state.Clearing.ID,
			RowVersion:      state.Clearing.RowVersion,
			ClearedAmount:   ratToNumeric(grCleared),
			RemainingAmount: ratToNumeric(newGRRem),
			Status:          grStatus,
			UpdatedBy:       sysActor,
		}},
		OpenItemUpdates: []repository.OpenItemUpdate{{
			ID:                        state.OpenItem.ID,
			RowVersion:                state.OpenItem.RowVersion,
			RemainingAmount:           ratToNumeric(newOIRem),
			RemainingFunctionalAmount: ratToNumeric(newOIRemFn),
			Status:                    oiStatus,
			UpdatedBy:                 sysActor,
		}},
		OpenItemCreates: []repository.OpenItemCreate{{
			Params: gldb.CreateOpenItemParams{
				OrganizationID:            org,
				AccountID:                 acctAPControl,
				SourceModule:              "AP",
				SourceDocumentID:          invoiceID,
				SourceDocumentRef:         src,
				Side:                      "Credit",
				CurrencyCode:              ccy,
				ExchangeRate:              rateNum,
				OriginalAmount:            invNum,
				RemainingAmount:           invNum,
				OriginalFunctionalAmount:  ratToNumeric(apFn),
				RemainingFunctionalAmount: ratToNumeric(apFn),
				BusinessPartnerID:         vendorID,
				DueDate:                   due,
				Status:                    "Open",
				CreatedBy:                 sysActor,
			},
			JournalIndex: 0,
			LineNo:       apLineNo,
		}},
		ClearingDocs: []repository.ClearingDocCreate{{
			Params: gldb.CreateClearingDocumentParams{
				OrganizationID:    org,
				OpenItemID:        state.OpenItem.ID,
				GrIrClearingID:    &grID,
				ClearingType:      "GRIR_INVOICE",
				ClearingDate:      pd,
				SourceDocumentRef: &src,
				ClearingAmount:    ratToNumeric(cleared),
				DiscountAmount:    zeroNumeric(),
				FunctionalAmount:  ratToNumeric(fRel),
				RemainingAmount:   ratToNumeric(newOIRem),
				FxGainLossAmount:  ratToNumeric(fxGain),
				CreatedBy:         sysActor,
			},
			JournalIndex:   0,
			FXJournalIndex: fxIdx,
		}},
	}
	_, err = x.repo.ConsumeAndPostPlan(ctx, scope, plan)
	return err
}

// ---- ar.invoice.issued ------------------------------------------------------

func (x *Consumer) handleARInvoice(ctx context.Context, env eventbus.Envelope, org, eventID, corr uuid.UUID, p srcPayload) error {
	scope := []uuid.UUID{org}
	amtRaw := firstNonEmpty(p.TotalAmount, p.Amount, "0")
	amtNum, err := platform.ParseNumeric(amtRaw)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid subledger amount %q: %w", amtRaw, err)}
	}
	amtRat := platform.NumericToRat(amtNum)
	if amtRat.Sign() <= 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("subledger amount must be > 0, got %q", amtRaw)}
	}
	src := firstNonEmpty(p.InvoiceNo, p.Reference, env.AggregateID)
	if strings.TrimSpace(src) == "" {
		return eventbus.ErrPoison{Err: fmt.Errorf("missing invoiceNo")}
	}
	ccy := parseCurrencyCode(p.CurrencyCode)
	rateNum, rateRat, err := parseRateStrict(p.ExchangeRate)
	if err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	pd := parsePostingDate(p.InvoiceDate, env)
	due := pd
	if d, derr := platform.ParseDate(p.DueDate); derr == nil {
		due = d
	}
	periodID := periodFromPayload(p)
	customerID := optionalUUID(p.CustomerID)
	invoiceID := optionalUUID(p.InvoiceID)

	lines := []gldb.CreateJournalLineParams{
		debitLine(1, org, acctARControl, amtNum),
		creditLine(2, org, acctRevenue, amtNum),
	}
	if err := balanceFunctional(lines, rateRat, 1); err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	entry := newJournalEntry(org, journalNoFor("AUTO-", src), sourceModule(env.EventType), src, pd, periodID, ccy, rateNum, corr)
	fn := lines[0].FunctionalAmount
	plan := repository.PostPlan{
		Mark: gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType},
		Journals: []repository.JournalSpec{{
			Entry: entry, Lines: lines, SourceEventType: env.EventType, SourceDocRef: src,
		}},
		OpenItemCreates: []repository.OpenItemCreate{{
			Params: gldb.CreateOpenItemParams{
				OrganizationID:            org,
				AccountID:                 acctARControl,
				SourceModule:              "AR",
				SourceDocumentID:          invoiceID,
				SourceDocumentRef:         src,
				Side:                      "Debit",
				CurrencyCode:              ccy,
				ExchangeRate:              rateNum,
				OriginalAmount:            amtNum,
				RemainingAmount:           amtNum,
				OriginalFunctionalAmount:  fn,
				RemainingFunctionalAmount: fn,
				BusinessPartnerID:         customerID,
				DueDate:                   due,
				Status:                    "Open",
				CreatedBy:                 sysActor,
			},
			JournalIndex: 0,
			LineNo:       1,
		}},
	}
	_, err = x.repo.ConsumeAndPostPlan(ctx, scope, plan)
	return err
}

// ---- treasury.payment.settled -> open item clearing, Skonto, realized FX ----

type clearingAccumulator struct {
	item          gldb.GlOpenItem
	remAmount     *big.Rat
	remFunctional *big.Rat
}

type paymentAllocResult struct {
	openItem               gldb.GlOpenItem
	allocated              *big.Rat
	discount               *big.Rat
	gross                  *big.Rat
	functionalRelieved     *big.Rat
	newRemaining           *big.Rat
	newRemainingFunctional *big.Rat
	status                 string
	controlFunctional      *big.Rat
	fxGain                 *big.Rat
}

func (x *Consumer) handlePaymentSettled(ctx context.Context, env eventbus.Envelope, org, eventID, corr uuid.UUID, p srcPayload) error {
	scope := []uuid.UUID{org}
	incoming := strings.EqualFold(strings.TrimSpace(p.PaymentType), "Incoming")
	module, side := "AP", "Credit"
	if incoming {
		module, side = "AR", "Debit"
	}

	type rawAlloc struct {
		ref       string
		allocated *big.Rat
		discount  *big.Rat
	}
	var parsed []rawAlloc
	for _, a := range p.Allocations {
		if a.InvoiceType != "" && !strings.EqualFold(strings.TrimSpace(a.InvoiceType), module) {
			continue
		}
		ref := firstNonEmpty(strings.TrimSpace(a.InvoiceID), strings.TrimSpace(a.TargetDocumentRef))
		if ref == "" {
			continue
		}
		allocNum, err := platform.ParseOptionalNumeric(a.AllocatedAmount)
		if err != nil {
			return eventbus.ErrPoison{Err: fmt.Errorf("invalid allocatedAmount %q: %w", a.AllocatedAmount, err)}
		}
		allocRat := platform.NumericToRat(allocNum)
		if allocRat.Sign() < 0 {
			return eventbus.ErrPoison{Err: fmt.Errorf("allocatedAmount tidak boleh negatif: %q", a.AllocatedAmount)}
		}
		if allocRat.Sign() == 0 {
			continue
		}
		discNum, err := platform.ParseOptionalNumeric(a.DiscountAmount)
		if err != nil {
			return eventbus.ErrPoison{Err: fmt.Errorf("invalid discountAmount %q: %w", a.DiscountAmount, err)}
		}
		discRat := platform.NumericToRat(discNum)
		if discRat.Sign() < 0 {
			return eventbus.ErrPoison{Err: fmt.Errorf("discountAmount tidak boleh negatif: %q", a.DiscountAmount)}
		}
		parsed = append(parsed, rawAlloc{ref: ref, allocated: allocRat, discount: discRat})
	}
	if len(parsed) == 0 {
		return x.postLegacyPayment(ctx, env, org, eventID, corr, p)
	}

	payRaw := firstNonEmpty(p.TotalAmount, p.Amount, p.NetBookValue, "0")
	payNum, err := platform.ParseNumeric(payRaw)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid payment amount %q: %w", payRaw, err)}
	}
	payRat := platform.NumericToRat(payNum)
	if payRat.Sign() <= 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("payment amount must be > 0, got %q", payRaw)}
	}
	rateNum, rateRat, err := parseRateStrict(p.ExchangeRate)
	if err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	ccy := parseCurrencyCode(p.CurrencyCode)
	pd := parsePostingDate(p.PaymentDate, env)
	periodID := periodFromPayload(p)
	src := firstNonEmpty(p.InvoiceNo, p.RunNo, p.PaymentNo, p.Reference, p.AssetNo, env.AggregateID)
	if strings.TrimSpace(src) == "" {
		return eventbus.ErrPoison{Err: fmt.Errorf("missing paymentNo")}
	}

	cache := map[string]*clearingAccumulator{}
	itemsByID := map[uuid.UUID]*clearingAccumulator{}
	var results []paymentAllocResult
	for _, a := range parsed {
		key := module + "|" + a.ref
		acc := cache[key]
		if acc == nil {
			item, found, ferr := x.repo.GetOpenItemForClearing(ctx, scope, org, module, a.ref, side)
			if ferr != nil {
				return ferr
			}
			if !found {
				continue
			}
			if existing, ok := itemsByID[item.ID]; ok {
				acc = existing
			} else {
				acc = &clearingAccumulator{
					item:          item,
					remAmount:     platform.NumericToRat(item.RemainingAmount),
					remFunctional: platform.NumericToRat(item.RemainingFunctionalAmount),
				}
				itemsByID[item.ID] = acc
			}
			cache[key] = acc
		}
		gross := new(big.Rat).Add(a.allocated, a.discount)
		if gross.Sign() <= 0 {
			continue
		}
		if gross.Cmp(acc.remAmount) > 0 {
			return eventbus.ErrPoison{Err: fmt.Errorf("over-clearing open item %s: gross %s > remaining %s",
				acc.item.ID, gross.FloatString(4), acc.remAmount.FloatString(4))}
		}
		full := gross.Cmp(acc.remAmount) == 0
		var fRel *big.Rat
		if full {
			fRel = new(big.Rat).Set(acc.remFunctional)
		} else {
			f := new(big.Rat).Mul(acc.remFunctional, gross)
			f.Quo(f, acc.remAmount)
			fRel, _ = quantize4(f)
			if fRel.Cmp(acc.remFunctional) > 0 {
				fRel = new(big.Rat).Set(acc.remFunctional)
			}
		}
		newRemFn := new(big.Rat).Sub(acc.remFunctional, fRel)
		newRemAmt := new(big.Rat).Sub(acc.remAmount, gross)
		status := "PartiallyCleared"
		if full {
			status = "Cleared"
			newRemAmt = new(big.Rat)
			newRemFn = new(big.Rat)
		}
		controlFn, _ := quantize4(new(big.Rat).Mul(gross, rateRat))
		fxGain := new(big.Rat).Sub(fRel, controlFn)
		if incoming {
			fxGain = new(big.Rat).Sub(controlFn, fRel)
		}
		results = append(results, paymentAllocResult{
			openItem:               acc.item,
			allocated:              new(big.Rat).Set(a.allocated),
			discount:               new(big.Rat).Set(a.discount),
			gross:                  new(big.Rat).Set(gross),
			functionalRelieved:     fRel,
			newRemaining:           newRemAmt,
			newRemainingFunctional: newRemFn,
			status:                 status,
			controlFunctional:      controlFn,
			fxGain:                 fxGain,
		})
		acc.remAmount = newRemAmt
		acc.remFunctional = newRemFn
	}
	if len(results) == 0 {
		return x.postLegacyPayment(ctx, env, org, eventID, corr, p)
	}

	totalAllocated := new(big.Rat)
	totalDiscount := new(big.Rat)
	for _, r := range results {
		totalAllocated.Add(totalAllocated, r.allocated)
		totalDiscount.Add(totalDiscount, r.discount)
	}
	if totalAllocated.Cmp(payRat) > 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("allocatedAmount melebihi amount pembayaran")}
	}
	unallocated := new(big.Rat).Sub(payRat, totalAllocated)
	bank := acctCashClear
	if u, perr := uuid.Parse(strings.TrimSpace(p.GlAccountID)); perr == nil && u != uuid.Nil {
		bank = u
	}

	discountAcct := uuid.Nil
	if totalDiscount.Sign() > 0 {
		key, fallback := "SKT", acctDiscountRecv
		if incoming {
			key, fallback = "SKV", acctDiscountGrant
		}
		discountAcct, err = x.account(ctx, org, key, fallback)
		if err != nil {
			return err
		}
	}

	var lines []gldb.CreateJournalLineParams
	bankIdx := 0
	var lineNo int32 = 1
	if incoming {
		lines = append(lines, debitLine(lineNo, org, bank, ratToNumeric(payRat)))
		lineNo++
		if totalDiscount.Sign() > 0 {
			lines = append(lines, debitLine(lineNo, org, discountAcct, ratToNumeric(totalDiscount)))
			lineNo++
		}
		for _, r := range results {
			lines = append(lines, creditLine(lineNo, org, r.openItem.AccountID, ratToNumeric(r.gross)))
			lineNo++
		}
		if unallocated.Sign() > 0 {
			lines = append(lines, creditLine(lineNo, org, acctARControl, ratToNumeric(unallocated)))
			lineNo++
		}
	} else {
		for _, r := range results {
			lines = append(lines, debitLine(lineNo, org, r.openItem.AccountID, ratToNumeric(r.gross)))
			lineNo++
		}
		if unallocated.Sign() > 0 {
			lines = append(lines, debitLine(lineNo, org, acctAPControl, ratToNumeric(unallocated)))
			lineNo++
		}
		bankIdx = len(lines)
		lines = append(lines, creditLine(lineNo, org, bank, ratToNumeric(payRat)))
		lineNo++
		if totalDiscount.Sign() > 0 {
			lines = append(lines, creditLine(lineNo, org, discountAcct, ratToNumeric(totalDiscount)))
			lineNo++
		}
	}
	if err := balanceFunctional(lines, rateRat, bankIdx); err != nil {
		return eventbus.ErrPoison{Err: err}
	}

	needGain, needLoss := false, false
	for _, r := range results {
		if r.fxGain.Sign() > 0 {
			needGain = true
		} else if r.fxGain.Sign() < 0 {
			needLoss = true
		}
	}
	fxGainAcct, fxLossAcct := uuid.Nil, uuid.Nil
	if needGain {
		fxGainAcct, err = x.account(ctx, org, "FXG", acctFXGain)
		if err != nil {
			return err
		}
	}
	if needLoss {
		fxLossAcct, err = x.account(ctx, org, "FXL", acctFXLoss)
		if err != nil {
			return err
		}
	}
	var fxLines []gldb.CreateJournalLineParams
	fxLineNo := int32(1)
	for _, r := range results {
		if r.fxGain.Sign() == 0 {
			continue
		}
		if r.fxGain.Sign() > 0 {
			fxLines = append(fxLines,
				debitLine(fxLineNo, org, r.openItem.AccountID, ratToNumeric(r.fxGain)),
				creditLine(fxLineNo+1, org, fxGainAcct, ratToNumeric(r.fxGain)),
			)
		} else {
			mag := new(big.Rat).Neg(r.fxGain)
			fxLines = append(fxLines,
				debitLine(fxLineNo, org, fxLossAcct, ratToNumeric(mag)),
				creditLine(fxLineNo+1, org, r.openItem.AccountID, ratToNumeric(mag)),
			)
		}
		fxLineNo += 2
	}
	fxIdx := -1
	journals := []repository.JournalSpec{{
		Entry: newJournalEntry(org, journalNoFor("AUTO-", src), sourceModule(env.EventType), src, pd, periodID, ccy, rateNum, corr),
		Lines: lines, SourceEventType: env.EventType, SourceDocRef: src,
	}}
	if len(fxLines) > 0 {
		setFunctional(fxLines, big.NewRat(1, 1))
		journals = append(journals, repository.JournalSpec{
			Entry: newFXJournal(org, src, pd, periodID, corr), Lines: fxLines, SourceEventType: env.EventType, SourceDocRef: src,
		})
		fxIdx = 1
	}

	var updates []repository.OpenItemUpdate
	for _, acc := range itemsByID {
		status := "PartiallyCleared"
		if acc.remAmount.Sign() == 0 {
			status = "Cleared"
		}
		updates = append(updates, repository.OpenItemUpdate{
			ID:                        acc.item.ID,
			RowVersion:                acc.item.RowVersion,
			RemainingAmount:           ratToNumeric(acc.remAmount),
			RemainingFunctionalAmount: ratToNumeric(acc.remFunctional),
			Status:                    status,
			UpdatedBy:                 sysActor,
		})
	}
	docs := make([]repository.ClearingDocCreate, 0, len(results))
	for _, r := range results {
		docFX := -1
		if fxIdx >= 0 && r.fxGain.Sign() != 0 {
			docFX = fxIdx
		}
		docs = append(docs, repository.ClearingDocCreate{
			Params: gldb.CreateClearingDocumentParams{
				OrganizationID:    org,
				OpenItemID:        r.openItem.ID,
				ClearingType:      "PAYMENT",
				ClearingDate:      pd,
				SourceDocumentRef: &src,
				ClearingAmount:    ratToNumeric(r.gross),
				DiscountAmount:    ratToNumeric(r.discount),
				FunctionalAmount:  ratToNumeric(r.functionalRelieved),
				RemainingAmount:   ratToNumeric(r.newRemaining),
				FxGainLossAmount:  ratToNumeric(r.fxGain),
				CreatedBy:         sysActor,
			},
			JournalIndex:   0,
			FXJournalIndex: docFX,
		})
	}
	plan := repository.PostPlan{
		Mark:            gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType},
		Journals:        journals,
		OpenItemUpdates: updates,
		ClearingDocs:    docs,
	}
	_, err = x.repo.ConsumeAndPostPlan(ctx, scope, plan)
	return err
}

// postLegacyPayment preserves the pre-Wave-6.2 treasury settlement posting for
// events whose allocations do not match any AP/AR open item.
func (x *Consumer) postLegacyPayment(ctx context.Context, env eventbus.Envelope, org, eventID, corr uuid.UUID, p srcPayload) error {
	pd := parseDate(firstNonEmpty(p.InvoiceDate, p.PaymentDate))
	if !pd.Valid {
		t := env.OccurredAt
		if t.IsZero() {
			t = time.Now().UTC()
		}
		pd = pgtype.Date{Time: t, Valid: true}
	}
	amtRaw := firstNonEmpty(p.TotalAmount, p.Amount, p.NetBookValue, "0")
	amtNum, err := platform.ParseNumeric(amtRaw)
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid subledger amount %q: %w", amtRaw, err)}
	}
	amtRat := platform.NumericToRat(amtNum)
	if amtRat == nil || amtRat.Sign() <= 0 {
		return eventbus.ErrPoison{Err: fmt.Errorf("subledger amount must be > 0, got %q", amtRaw)}
	}
	bank := acctCashClear
	if u, e := uuid.Parse(strings.TrimSpace(p.GlAccountID)); e == nil && u != uuid.Nil {
		bank = u
	}
	debitAcct, creditAcct := acctAPControl, bank
	if strings.EqualFold(strings.TrimSpace(p.PaymentType), "Incoming") {
		debitAcct, creditAcct = bank, acctARControl
	}
	periodID := glPeriod
	if u, e := uuid.Parse(strings.TrimSpace(p.FiscalPeriodID)); e == nil && u != uuid.Nil {
		periodID = u
	}
	exRate, err := platform.ParseOptionalNumeric(firstNonEmpty(p.ExchangeRate, "1.00000000"))
	if err != nil {
		return eventbus.ErrPoison{Err: fmt.Errorf("invalid exchangeRate %q: %w", p.ExchangeRate, err)}
	}
	exRateRat := platform.NumericToRat(exRate)
	if exRateRat == nil || exRateRat.Sign() <= 0 {
		exRate, _ = platform.ParseNumeric("1.00000000")
		exRateRat = big.NewRat(1, 1)
	}
	fnNum, ferr := platform.RatToNumeric(new(big.Rat).Mul(amtRat, exRateRat), 4)
	if ferr != nil {
		fnNum = amtNum
	}
	src := firstNonEmpty(p.InvoiceNo, p.RunNo, p.PaymentNo, p.Reference, p.AssetNo, env.AggregateID)
	entry := newJournalEntry(org, journalNoFor("AUTO-", src), sourceModule(env.EventType), src, pd, periodID, parseCurrencyCode(p.CurrencyCode), exRate, corr)
	zero := zeroNumeric()
	lines := []gldb.CreateJournalLineParams{
		{OrganizationID: org, LineNo: 1, AccountID: debitAcct, DebitAmount: amtNum, CreditAmount: zero, FunctionalAmount: fnNum, CreatedBy: sysActor},
		{OrganizationID: org, LineNo: 2, AccountID: creditAcct, DebitAmount: zero, CreditAmount: amtNum, FunctionalAmount: fnNum, CreatedBy: sysActor},
	}
	_, err = x.repo.ConsumeAndPost(ctx, []uuid.UUID{org},
		gldb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType}, entry, lines, env.EventType, src)
	return err
}

func resolvePeriodStatus(eventType, payloadStatus string) (string, bool) {
	switch eventType {
	case "financialclose.period.closed":
		return "Closed", true
	case "financialclose.period.locked":
		return "Locked", true
	case "financialclose.period.reopened":
		return "Open", true
	case "coa.period.updated":
		st := strings.TrimSpace(payloadStatus)
		if st == "" {
			st = "Open"
		}
		return st, true
	default:
		return "", false
	}
}

func resolveAccounts(eventType string) (debit, credit uuid.UUID, ok bool) {
	switch eventType {
	case "ar.invoice.issued":
		return acctARControl, acctRevenue, true
	case "ap.invoice.recorded":
		return acctExpense, acctAPControl, true
	case "inventory.goods.issued":
		return acctCOGS, acctInventory, true
	case "payroll.run.completed":
		return acctPayrollExp, acctPayrollPayab, true
	case "fixedasset.asset.acquired":
		return acctFixedAsset, acctCashClear, true
	case "fixedasset.depreciation.posted":
		return acctDepExpense, acctAccumDep, true
	case "fixedasset.asset.disposed":
		return acctCashClear, acctFixedAsset, true
	case "treasury.payment.settled":
		return acctAPControl, acctCashClear, true
	default:
		return uuid.Nil, uuid.Nil, false
	}
}

func parseDate(s string) pgtype.Date {
	d, err := platform.ParseDate(s)
	if err != nil {
		return pgtype.Date{}
	}
	return d
}

func firstNonEmpty(vals ...string) string {
	return httpx.FirstNonEmpty(vals...)
}
