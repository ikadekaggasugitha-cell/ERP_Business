package httpapi

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) budgetAvailabilityCheck(w http.ResponseWriter, r *http.Request) {
	if !httpx.HasPermission(r.Context(), "project:read") && !httpx.HasPermission(r.Context(), "project:write") {
		httpx.WriteError(w, r, httpx.Forbidden("project:read permission required"))
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	projectID, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		WBSElementID    string `json:"wbsElementId"`
		RequestedAmount string `json:"requestedAmount"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	var wbsFilter *uuid.UUID
	if rawWbs := strings.TrimSpace(req.WBSElementID); rawWbs != "" && rawWbs != "ALL" {
		uid, err := httpx.ParseUUIDParam("wbsElementId", rawWbs)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		wbsFilter = &uid
	}
	reqNum, err := parsePositiveNumeric(req.RequestedAmount, "requestedAmount")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	reqRat := platform.NumericToRat(reqNum)

	budgets, err := s.store.ListBudgets(r.Context(), scope, projectID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	costs, err := s.store.ListCosts(r.Context(), scope, projectID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	budgetTotal := new(big.Rat)
	fallbackTotal := new(big.Rat)
	for _, b := range budgets {
		if wbsFilter != nil && b.WbsElementID != *wbsFilter {
			continue
		}
		amt := platform.NumericToRat(b.BudgetAmount)
		if amt == nil {
			continue
		}
		fallbackTotal.Add(fallbackTotal, amt)
		if b.Status == "Approved" || b.IsBaseline {
			budgetTotal.Add(budgetTotal, amt)
		}
	}
	if budgetTotal.Sign() == 0 {
		budgetTotal = fallbackTotal
	}

	actualSpent := new(big.Rat)
	for _, c := range costs {
		if wbsFilter != nil && c.WbsElementID != *wbsFilter {
			continue
		}
		if amt := platform.NumericToRat(c.Amount); amt != nil {
			actualSpent.Add(actualSpent, amt)
		}
	}

	availableBudget := new(big.Rat).Sub(budgetTotal, actualSpent)
	projectedSpent := new(big.Rat).Add(actualSpent, reqRat)
	utilPct := new(big.Rat)
	if budgetTotal.Sign() > 0 {
		utilPct.Mul(new(big.Rat).Quo(projectedSpent, budgetTotal), big.NewRat(100, 1))
	}

	controlStatus := "ALLOWED"
	if budgetTotal.Sign() == 0 {
		controlStatus = "NO_BUDGET"
	} else if projectedSpent.Cmp(budgetTotal) > 0 {
		controlStatus = "BLOCKED"
	} else if utilPct.Cmp(big.NewRat(85, 1)) >= 0 {
		controlStatus = "WARNING"
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"projectId":       projectID.String(),
		"wbsElementId":    req.WBSElementID,
		"budgetTotal":     budgetTotal.FloatString(4),
		"actualSpent":     actualSpent.FloatString(4),
		"availableBudget": availableBudget.FloatString(4),
		"requestedAmount": reqRat.FloatString(4),
		"projectedSpent":  projectedSpent.FloatString(4),
		"utilizationPct":  utilPct.FloatString(2),
		"controlStatus":   controlStatus,
	})
}
