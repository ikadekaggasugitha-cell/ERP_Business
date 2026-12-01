package httpapi

import (
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) fxRevaluation(w http.ResponseWriter, r *http.Request) {
	scope, _, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Positions []repository.FXPositionInput `json:"positions"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if len(req.Positions) == 0 {
		httpx.WriteError(w, r, httpx.BadRequest("at least one FX position is required"))
		return
	}
	res, err := s.repo.RunFXRevaluationAndEmit(r.Context(), scope, id, req.Positions, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, 0, res)
}

func (s *Server) autoReversals(w http.ResponseWriter, r *http.Request) {
	scope, _, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	runID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		ReversalDate string `json:"reversalDate"`
		Entries      []struct {
			Reference         string `json:"reference"`
			AccountCode       string `json:"accountCode"`
			ContraAccountCode string `json:"contraAccountCode"`
			Description       string `json:"description"`
			Amount            string `json:"amount"`
		} `json:"entries"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	revDate := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	if strings.TrimSpace(req.ReversalDate) != "" {
		if _, perr := platform.ParseDate(req.ReversalDate); perr != nil {
			httpx.WriteError(w, r, httpx.BadRequest("reversalDate must be YYYY-MM-DD"))
			return
		}
		revDate = strings.TrimSpace(req.ReversalDate)
	}
	if _, _, err := s.repo.GetClosingRun(r.Context(), scope, runID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	total := new(big.Rat)
	reversals := make([]map[string]any, 0, len(req.Entries))
	for i, e := range req.Entries {
		num, perr := platform.ParseNumeric(e.Amount)
		if perr != nil {
			httpx.WriteError(w, r, httpx.BadRequest("entries[].amount is invalid"))
			return
		}
		amt := platform.NumericToRat(num)
		if amt == nil || amt.Sign() <= 0 {
			httpx.WriteError(w, r, httpx.Unprocessable("INVALID_AMOUNT", "reversal entry amount must be > 0"))
			return
		}
		total.Add(total, amt)
		ref := httpx.DefaultString(e.Reference, "REV-"+runID.String()[:8])
		reversals = append(reversals, map[string]any{
			"lineNo":        i + 1,
			"reference":     ref,
			"reversalDate":  revDate,
			"debitAccount":  strings.TrimSpace(e.ContraAccountCode),
			"creditAccount": strings.TrimSpace(e.AccountCode),
			"description":   strings.TrimSpace(e.Description),
			"amount":        amt.FloatString(4),
			"status":        "PreviewGenerated",
		})
	}

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, 1, map[string]any{
		"closingRunId": runID,
		"reversalDate": revDate,
		"count":        len(reversals),
		"totalAmount":  total.FloatString(4),
		"reversals":    reversals,
	})
}

func (s *Server) verifySubledgers(w http.ResponseWriter, r *http.Request) {
	scope, _, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	runID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	run, tasks, err := s.repo.GetClosingRun(r.Context(), scope, runID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	subledgers := []string{"GL", "AP", "AR", "INVENTORY", "FIXED_ASSET"}
	openTaskBySub := make(map[string]int, len(subledgers))
	for _, t := range tasks {
		if strings.EqualFold(t.Status, "Completed") || strings.EqualFold(t.Status, "Skipped") {
			continue
		}
		upper := strings.ToUpper(t.TaskName)
		for _, sub := range subledgers {
			if strings.Contains(upper, sub) {
				openTaskBySub[sub]++
			}
		}
	}

	checks := make([]map[string]any, 0, len(subledgers))
	passed := 0
	failed := 0
	for _, sub := range subledgers {
		if n := openTaskBySub[sub]; n > 0 {
			failed++
			checks = append(checks, map[string]any{
				"subledger": sub,
				"status":    "FAILED",
				"openTasks": n,
				"detail":    "pending closing tasks remain for subledger",
			})
		} else {
			passed++
			checks = append(checks, map[string]any{
				"subledger": sub,
				"status":    "PASSED",
				"openTasks": 0,
				"detail":    "subledger ready for period close",
			})
		}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"closingRunId": run.ID,
		"runStatus":    run.Status,
		"readyToClose": failed == 0,
		"passedCount":  passed,
		"failedCount":  failed,
		"checks":       checks,
	})
}
