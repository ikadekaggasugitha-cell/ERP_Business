package httpapi

import (
	"math/big"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/consolidation-service/internal/consdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "consolidation:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListRuns(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, run := range rows {
		out = append(out, runDTO(run))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createRun(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req struct {
		ConsolidationGroupID uuid.UUID `json:"consolidationGroupId"`
		FiscalPeriodRef      uuid.UUID `json:"fiscalPeriodRef"`
		Version              int32     `json:"version"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.ConsolidationGroupID == uuid.Nil || req.FiscalPeriodRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("consolidationGroupId and fiscalPeriodRef are required"))
		return
	}
	ver := req.Version
	if ver <= 0 {
		ver = 1
	}
	created, err := s.repo.CreateRun(r.Context(), scope, consdb.CreateConsolidationRunParams{
		OrganizationID: scope[0], ConsolidationGroupID: req.ConsolidationGroupID,
		FiscalPeriodRef: req.FiscalPeriodRef, Version: ver, CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "status": created.Status, "rowVersion": created.RowVersion,
	})
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "consolidation:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	run, elims, adjs, err := s.repo.GetRunDetail(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	elimDTOs := make([]map[string]any, 0, len(elims))
	for _, e := range elims {
		elimDTOs = append(elimDTOs, eliminationEntryDTO(e))
	}
	adjDTOs := make([]map[string]any, 0, len(adjs))
	for _, a := range adjs {
		adjDTOs = append(adjDTOs, adjustmentDTO(a))
	}
	httpx.WriteIDResponse(w, http.StatusOK, run.RowVersion, map[string]any{
		"run": runDTO(run), "eliminations": elimDTOs, "adjustments": adjDTOs,
	})
}

func (s *Server) postEliminations(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	runID, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Entries []struct {
			EliminationRuleID *uuid.UUID `json:"eliminationRuleId,omitempty"`
			AccountRef        uuid.UUID  `json:"accountRef"`
			DebitAmount       string     `json:"debitAmount"`
			CreditAmount      string     `json:"creditAmount"`
			Description       *string    `json:"description,omitempty"`
		} `json:"entries"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if len(req.Entries) < 2 {
		httpx.WriteError(w, r, httpx.Unprocessable("CONSOLIDATION_UNBALANCED", "at least 2 balanced elimination entries are required"))
		return
	}
	totDr, totCr := new(big.Rat), new(big.Rat)
	params := make([]consdb.CreateEliminationEntryParams, 0, len(req.Entries))
	for _, e := range req.Entries {
		dr, err := platform.ParseOptionalNumeric(e.DebitAmount)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid debitAmount"))
			return
		}
		cr, err := platform.ParseOptionalNumeric(e.CreditAmount)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid creditAmount"))
			return
		}
		drRat, crRat := platform.NumericToRat(dr), platform.NumericToRat(cr)
		if drRat.Sign() < 0 || crRat.Sign() < 0 || (drRat.Sign() > 0 && crRat.Sign() > 0) || (drRat.Sign() == 0 && crRat.Sign() == 0) {
			httpx.WriteError(w, r, httpx.Unprocessable("INVALID_ENTRY_LINE", "each elimination entry must have strictly one positive debit or credit amount"))
			return
		}
		totDr.Add(totDr, drRat)
		totCr.Add(totCr, crRat)
		params = append(params, consdb.CreateEliminationEntryParams{
			OrganizationID: scope[0], ConsolidationRunID: runID, EliminationRuleID: e.EliminationRuleID,
			AccountRef: e.AccountRef, DebitAmount: dr, CreditAmount: cr, Description: e.Description, CreatedBy: user,
		})
	}
	if totDr.Sign() <= 0 || totDr.Cmp(totCr) != 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("CONSOLIDATION_UNBALANCED", "elimination entries must balance (debit == credit > 0)"))
		return
	}
	next, err := s.repo.PostEliminations(r.Context(), scope, runID, rowVer, params, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": runID, "status": "Eliminated", "rowVersion": next})
}

func (s *Server) postAdjustments(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireWrite(w, r)
	if !ok {
		return
	}
	runID, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Adjustments []struct {
			AccountRef     uuid.UUID `json:"accountRef"`
			DebitAmount    string    `json:"debitAmount"`
			CreditAmount   string    `json:"creditAmount"`
			AdjustmentType string    `json:"adjustmentType"`
			Notes          *string   `json:"notes,omitempty"`
		} `json:"adjustments"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if len(req.Adjustments) < 2 {
		httpx.WriteError(w, r, httpx.Unprocessable("CONSOLIDATION_UNBALANCED", "at least 2 balanced adjustment entries are required"))
		return
	}
	totDr, totCr := new(big.Rat), new(big.Rat)
	params := make([]consdb.CreateConsolidationAdjustmentParams, 0, len(req.Adjustments))
	for _, a := range req.Adjustments {
		if a.AdjustmentType != "TopSide" && a.AdjustmentType != "Reclass" && a.AdjustmentType != "Policy" {
			httpx.WriteError(w, r, httpx.Unprocessable("INVALID_ADJUSTMENT_TYPE", "adjustmentType must be TopSide, Reclass, or Policy"))
			return
		}
		dr, err := platform.ParseOptionalNumeric(a.DebitAmount)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid debitAmount"))
			return
		}
		cr, err := platform.ParseOptionalNumeric(a.CreditAmount)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid creditAmount"))
			return
		}
		drRat, crRat := platform.NumericToRat(dr), platform.NumericToRat(cr)
		if drRat.Sign() < 0 || crRat.Sign() < 0 || (drRat.Sign() > 0 && crRat.Sign() > 0) || (drRat.Sign() == 0 && crRat.Sign() == 0) {
			httpx.WriteError(w, r, httpx.Unprocessable("INVALID_ENTRY_LINE", "each adjustment entry must have strictly one positive debit or credit amount"))
			return
		}
		totDr.Add(totDr, drRat)
		totCr.Add(totCr, crRat)
		params = append(params, consdb.CreateConsolidationAdjustmentParams{
			OrganizationID: scope[0], ConsolidationRunID: runID, AccountRef: a.AccountRef,
			DebitAmount: dr, CreditAmount: cr, AdjustmentType: a.AdjustmentType, Notes: a.Notes, CreatedBy: user,
		})
	}
	if totDr.Sign() <= 0 || totDr.Cmp(totCr) != 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("CONSOLIDATION_UNBALANCED", "adjustments must balance (debit == credit > 0)"))
		return
	}
	next, err := s.repo.PostAdjustments(r.Context(), scope, runID, rowVer, params, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": runID, "status": "Adjusted", "rowVersion": next})
}

func (s *Server) finalizeRun(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireApprove(w, r)
	if !ok {
		return
	}
	runID, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, nil)
	if done {
		return
	}
	defer release()
	next, err := s.repo.FinalizeRunAndEmit(r.Context(), scope, runID, rowVer, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": runID, "status": "Finalized", "rowVersion": next})
}
