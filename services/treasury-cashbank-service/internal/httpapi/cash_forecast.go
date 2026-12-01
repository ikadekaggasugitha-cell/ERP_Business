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

func (s *Server) cashPosition(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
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
	type ccyAgg struct {
		settledIn  *big.Rat
		settledOut *big.Rat
		pendingIn  *big.Rat
		pendingOut *big.Rat
		in30       *big.Rat
		out30      *big.Rat
		in60       *big.Rat
		out60      *big.Rat
		in90       *big.Rat
		out90      *big.Rat
	}
	newAgg := func() *ccyAgg {
		return &ccyAgg{
			settledIn: new(big.Rat), settledOut: new(big.Rat),
			pendingIn: new(big.Rat), pendingOut: new(big.Rat),
			in30: new(big.Rat), out30: new(big.Rat),
			in60: new(big.Rat), out60: new(big.Rat),
			in90: new(big.Rat), out90: new(big.Rat),
		}
	}
	byCcy := make(map[string]*ccyAgg)
	for _, b := range banks {
		ccy := strings.ToUpper(httpx.DefaultString(b.CurrencyCode, "IDR"))
		bankCcy[b.ID] = ccy
		if _, ok := byCcy[ccy]; !ok {
			byCcy[ccy] = newAgg()
		}
	}

	now := time.Now().UTC().Truncate(24 * time.Hour)
	for _, p := range payments {
		ccy, ok := bankCcy[p.BankAccountID]
		if !ok {
			ccy = "IDR"
		}
		agg, ok := byCcy[ccy]
		if !ok {
			agg = newAgg()
			byCcy[ccy] = agg
		}
		amt := platform.NumericToRat(p.Amount)
		if amt == nil {
			continue
		}
		absAmt := new(big.Rat).Abs(amt)
		isIn := strings.EqualFold(p.PaymentType, "Incoming")
		if p.Status == "Settled" || p.Status == "Reconciled" {
			if isIn {
				agg.settledIn.Add(agg.settledIn, absAmt)
			} else {
				agg.settledOut.Add(agg.settledOut, absAmt)
			}
		} else if p.Status == "Draft" || p.Status == "Approved" {
			if isIn {
				agg.pendingIn.Add(agg.pendingIn, absAmt)
			} else {
				agg.pendingOut.Add(agg.pendingOut, absAmt)
			}
			days := 0
			if p.PaymentDate.Valid {
				days = int(p.PaymentDate.Time.UTC().Truncate(24*time.Hour).Sub(now).Hours() / 24)
			}
			switch {
			case days <= 30:
				if isIn {
					agg.in30.Add(agg.in30, absAmt)
				} else {
					agg.out30.Add(agg.out30, absAmt)
				}
			case days <= 60:
				if isIn {
					agg.in60.Add(agg.in60, absAmt)
				} else {
					agg.out60.Add(agg.out60, absAmt)
				}
			default:
				if isIn {
					agg.in90.Add(agg.in90, absAmt)
				} else {
					agg.out90.Add(agg.out90, absAmt)
				}
			}
		}
	}

	fmtRat := func(r *big.Rat) string {
		n, _ := platform.RatToNumeric(r, 4)
		return platform.FormatNumeric(n, 4)
	}
	ccys := make([]string, 0, len(byCcy))
	for c := range byCcy {
		ccys = append(ccys, c)
	}
	sort.Strings(ccys)

	positions := make([]map[string]any, 0, len(ccys))
	for _, ccy := range ccys {
		a := byCcy[ccy]
		netCash := new(big.Rat).Sub(a.settledIn, a.settledOut)
		net30 := new(big.Rat).Sub(a.in30, a.out30)
		net60 := new(big.Rat).Sub(a.in60, a.out60)
		net90 := new(big.Rat).Sub(a.in90, a.out90)
		proj30 := new(big.Rat).Add(netCash, net30)
		proj60 := new(big.Rat).Add(proj30, net60)
		proj90 := new(big.Rat).Add(proj60, net90)

		positions = append(positions, map[string]any{
			"currencyCode":   ccy,
			"settledInflow":  fmtRat(a.settledIn),
			"settledOutflow": fmtRat(a.settledOut),
			"netBalance":     fmtRat(netCash),
			"pendingInflow":  fmtRat(a.pendingIn),
			"pendingOutflow": fmtRat(a.pendingOut),
			"forecast": map[string]any{
				"days30": map[string]any{"inflow": fmtRat(a.in30), "outflow": fmtRat(a.out30), "net": fmtRat(net30), "projectedBalance": fmtRat(proj30)},
				"days60": map[string]any{"inflow": fmtRat(a.in60), "outflow": fmtRat(a.out60), "net": fmtRat(net60), "projectedBalance": fmtRat(proj60)},
				"days90": map[string]any{"inflow": fmtRat(a.in90), "outflow": fmtRat(a.out90), "net": fmtRat(net90), "projectedBalance": fmtRat(proj90)},
			},
		})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"asOfDate":   now.Format("2006-01-02"),
		"bankCount":  len(banks),
		"currencies": positions,
	})
}
