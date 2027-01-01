package httpapi

import (
	"math/big"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type forecastBucketDTO struct {
	Inflow  string `json:"inflow"`
	Outflow string `json:"outflow"`
	Net     string `json:"net"`
}

type forecastCurrencyDTO struct {
	CurrencyCode string                       `json:"currencyCode"`
	BySource     map[string]forecastBucketDTO `json:"bySource"`
	Days30       forecastBucketDTO            `json:"days30"`
	Days60       forecastBucketDTO            `json:"days60"`
	Days90       forecastBucketDTO            `json:"days90"`
	Beyond90     forecastBucketDTO            `json:"beyond90"`
	Total        forecastBucketDTO            `json:"total"`
}

type cashForecastResult struct {
	AsOfDate     string                `json:"asOfDate"`
	Currencies   []forecastCurrencyDTO `json:"currencies"`
	LineCount    int                   `json:"lineCount"`
	PaymentCount int                   `json:"paymentCount"`
}

type ratFlow struct {
	in  *big.Rat
	out *big.Rat
}

func newRatFlow() *ratFlow {
	return &ratFlow{in: new(big.Rat), out: new(big.Rat)}
}

func (f *ratFlow) add(direction string, amount *big.Rat) {
	if direction == "Inflow" {
		f.in.Add(f.in, amount)
	} else {
		f.out.Add(f.out, amount)
	}
}

func formatRat4(r *big.Rat) string {
	n, _ := platform.RatToNumeric(r, 4)
	return platform.FormatNumeric(n, 4)
}

func toBucketDTO(f *ratFlow) forecastBucketDTO {
	net := new(big.Rat).Sub(f.in, f.out)
	return forecastBucketDTO{
		Inflow:  formatRat4(f.in),
		Outflow: formatRat4(f.out),
		Net:     formatRat4(net),
	}
}

type ccyForecastAccum struct {
	bySource map[string]*ratFlow
	days30   *ratFlow
	days60   *ratFlow
	days90   *ratFlow
	beyond90 *ratFlow
	total    *ratFlow
}

func newCcyForecastAccum() *ccyForecastAccum {
	return &ccyForecastAccum{
		bySource: map[string]*ratFlow{},
		days30:   newRatFlow(),
		days60:   newRatFlow(),
		days90:   newRatFlow(),
		beyond90: newRatFlow(),
		total:    newRatFlow(),
	}
}

func (a *ccyForecastAccum) add(source, direction, currency string, amount *big.Rat, expected time.Time, asOfDay time.Time) {
	if amount == nil || amount.Sign() <= 0 {
		return
	}
	src, ok := a.bySource[source]
	if !ok {
		src = newRatFlow()
		a.bySource[source] = src
	}
	src.add(direction, amount)
	a.total.add(direction, amount)

	day := time.Date(expected.UTC().Year(), expected.UTC().Month(), expected.UTC().Day(), 0, 0, 0, 0, time.UTC)
	days := int(day.Sub(asOfDay).Hours() / 24)
	switch {
	case days <= 30:
		a.days30.add(direction, amount)
	case days <= 60:
		a.days60.add(direction, amount)
	case days <= 90:
		a.days90.add(direction, amount)
	default:
		a.beyond90.add(direction, amount)
	}
}

// buildCashForecast aggregates open PO/SO/AP/AR forecast lines and pending
// payments into 30/60/90-day buckets per currency using exact *big.Rat math.
func buildCashForecast(asOf time.Time, lines []treasurydb.ListOpenCashForecastLinesRow, payments []treasurydb.ListPaymentsRow, bankCcy map[uuid.UUID]string) cashForecastResult {
	asOfDay := time.Date(asOf.UTC().Year(), asOf.UTC().Month(), asOf.UTC().Day(), 0, 0, 0, 0, time.UTC)
	byCcy := map[string]*ccyForecastAccum{}
	getAcc := func(ccy string) *ccyForecastAccum {
		a, ok := byCcy[ccy]
		if !ok {
			a = newCcyForecastAccum()
			byCcy[ccy] = a
		}
		return a
	}

	lineCount := 0
	for _, l := range lines {
		amt := platform.NumericToRat(l.Amount)
		if amt == nil {
			continue
		}
		ccy := strings.ToUpper(strings.TrimSpace(l.CurrencyCode))
		if ccy == "" {
			ccy = "IDR"
		}
		getAcc(ccy).add(l.SourceType, l.Direction, ccy, amt, l.ExpectedDate.Time, asOfDay)
		lineCount++
	}

	paymentCount := 0
	for _, p := range payments {
		if p.Status != "Draft" && p.Status != "Approved" {
			continue
		}
		amt := platform.NumericToRat(p.Amount)
		if amt == nil {
			continue
		}
		absAmt := new(big.Rat).Abs(amt)
		direction := "Outflow"
		if strings.EqualFold(p.PaymentType, "Incoming") {
			direction = "Inflow"
		}
		ccy, ok := bankCcy[p.BankAccountID]
		if !ok || strings.TrimSpace(ccy) == "" {
			ccy = "IDR"
		}
		expected := p.PaymentDate.Time
		if !p.PaymentDate.Valid {
			expected = asOfDay
		}
		getAcc(ccy).add("PAYMENT", direction, ccy, absAmt, expected, asOfDay)
		paymentCount++
	}

	ccys := make([]string, 0, len(byCcy))
	for c := range byCcy {
		ccys = append(ccys, c)
	}
	sort.Strings(ccys)

	out := make([]forecastCurrencyDTO, 0, len(ccys))
	for _, ccy := range ccys {
		a := byCcy[ccy]
		sources := make(map[string]forecastBucketDTO, len(a.bySource))
		for src, f := range a.bySource {
			sources[src] = toBucketDTO(f)
		}
		out = append(out, forecastCurrencyDTO{
			CurrencyCode: ccy,
			BySource:     sources,
			Days30:       toBucketDTO(a.days30),
			Days60:       toBucketDTO(a.days60),
			Days90:       toBucketDTO(a.days90),
			Beyond90:     toBucketDTO(a.beyond90),
			Total:        toBucketDTO(a.total),
		})
	}
	return cashForecastResult{
		AsOfDate:     asOfDay.Format("2006-01-02"),
		Currencies:   out,
		LineCount:    lineCount,
		PaymentCount: paymentCount,
	}
}

func (s *Server) getCashForecast(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	lines, err := s.repo.ListOpenCashForecastLines(r.Context(), scope)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	banks, _, err := s.repo.ListBanksWithCount(r.Context(), scope, treasurydb.ListBankAccountsParams{Limit: 500, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	payments, _, err := s.repo.ListWithCount(r.Context(), scope, treasurydb.ListPaymentsParams{Limit: 1000, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	bankCcy := make(map[uuid.UUID]string, len(banks))
	for _, b := range banks {
		bankCcy[b.ID] = strings.ToUpper(strings.TrimSpace(b.CurrencyCode))
	}
	res := buildCashForecast(time.Now().UTC(), lines, payments, bankCcy)
	httpx.WriteJSON(w, http.StatusOK, res)
}
