package httpapi

import (
	"math/big"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) parallelLedgersCompare(w http.ResponseWriter, r *http.Request) {
	if !httpx.HasPermission(r.Context(), "gl.read") && !httpx.HasPermission(r.Context(), "gl:read") {
		httpx.WriteError(w, r, httpx.Forbidden("izin gl.read dibutuhkan"))
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	baseLedgerID, err := httpx.ParseUUIDParam("baseLedgerId", strings.TrimSpace(r.URL.Query().Get("baseLedgerId")))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	compareLedgerID, err := httpx.ParseUUIDParam("compareLedgerId", strings.TrimSpace(r.URL.Query().Get("compareLedgerId")))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	periodID, err := httpx.ParseUUIDParam("fiscalPeriodId", strings.TrimSpace(r.URL.Query().Get("fiscalPeriodId")))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	baseRows, _, err := s.repo.ListAccountBalances(r.Context(), scope, baseLedgerID, periodID, 5000, 0)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	cmpRows, _, err := s.repo.ListAccountBalances(r.Context(), scope, compareLedgerID, periodID, 5000, 0)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	type pair struct {
		base    *big.Rat
		compare *big.Rat
	}
	byAcct := make(map[uuid.UUID]*pair)
	ensure := func(id uuid.UUID) *pair {
		p, ok := byAcct[id]
		if !ok {
			p = &pair{base: new(big.Rat), compare: new(big.Rat)}
			byAcct[id] = p
		}
		return p
	}
	for _, row := range baseRows {
		if rBal := platform.NumericToRat(row.ClosingBalance); rBal != nil {
			ensure(row.AccountID).base.Add(ensure(row.AccountID).base, rBal)
		}
	}
	for _, row := range cmpRows {
		if rBal := platform.NumericToRat(row.ClosingBalance); rBal != nil {
			ensure(row.AccountID).compare.Add(ensure(row.AccountID).compare, rBal)
		}
	}

	acctIDs := make([]uuid.UUID, 0, len(byAcct))
	for id := range byAcct {
		acctIDs = append(acctIDs, id)
	}
	sort.Slice(acctIDs, func(i, j int) bool { return acctIDs[i].String() < acctIDs[j].String() })

	totalBase := new(big.Rat)
	totalCmp := new(big.Rat)
	totalVar := new(big.Rat)
	out := make([]map[string]any, 0, len(acctIDs))

	for _, id := range acctIDs {
		p := byAcct[id]
		variance := new(big.Rat).Sub(p.compare, p.base)
		totalBase.Add(totalBase, p.base)
		totalCmp.Add(totalCmp, p.compare)
		totalVar.Add(totalVar, variance)
		out = append(out, map[string]any{
			"accountId":      id.String(),
			"baseClosing":    p.base.FloatString(4),
			"compareClosing": p.compare.FloatString(4),
			"variance":       variance.FloatString(4),
			"hasAdjustment":  variance.Sign() != 0,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"baseLedgerId":    baseLedgerID.String(),
		"compareLedgerId": compareLedgerID.String(),
		"fiscalPeriodId":  periodID.String(),
		"rows":            out,
		"summary": map[string]string{
			"totalBase":     totalBase.FloatString(4),
			"totalCompare":  totalCmp.FloatString(4),
			"totalVariance": totalVar.FloatString(4),
		},
	})
}
