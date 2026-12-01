package httpapi

import (
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) capitalizeAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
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
		TransactionDate string `json:"transactionDate"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	txDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.TransactionDate) != "" {
		if d, perr := platform.ParseDate(req.TransactionDate); perr == nil {
			txDate = d
		} else {
			httpx.WriteError(w, r, httpx.BadRequest("transactionDate must be YYYY-MM-DD"))
			return
		}
	}
	next, err := s.repo.CapitalizeAndEmit(r.Context(), scope, id, rowVer, txDate, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": "Active", "rowVersion": next})
}

func (s *Server) depreciateAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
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
		FiscalPeriodRef     uuid.UUID `json:"fiscalPeriodRef"`
		RunDate             string    `json:"runDate"`
		UnitsProduced       string    `json:"unitsProduced,omitempty"`
		TotalEstimatedUnits string    `json:"totalEstimatedUnits,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.FiscalPeriodRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("fiscalPeriodRef is required"))
		return
	}
	runDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.RunDate) != "" {
		if d, perr := platform.ParseDate(req.RunDate); perr == nil {
			runDate = d
		} else {
			httpx.WriteError(w, r, httpx.BadRequest("runDate must be YYYY-MM-DD"))
			return
		}
	}
	var unitsProd, totalUnits *big.Rat
	if strings.TrimSpace(req.UnitsProduced) != "" || strings.TrimSpace(req.TotalEstimatedUnits) != "" {
		upNum, uerr := platform.ParseNumeric(req.UnitsProduced)
		tuNum, terr := platform.ParseNumeric(req.TotalEstimatedUnits)
		if uerr != nil || terr != nil || platform.NumericToRat(upNum).Sign() < 0 || platform.NumericToRat(tuNum).Sign() <= 0 {
			httpx.WriteError(w, r, httpx.BadRequest("unitsProduced (>=0) and totalEstimatedUnits (>0) must be valid decimals"))
			return
		}
		unitsProd = platform.NumericToRat(upNum)
		totalUnits = platform.NumericToRat(tuNum)
	}
	entry, depAmt, nbv, next, err := s.repo.DepreciateAndEmit(r.Context(), scope, id, rowVer, req.FiscalPeriodRef, runDate, unitsProd, totalUnits, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{
		"entryId": entry.ID, "depreciationAmount": depAmt, "netBookValue": nbv, "rowVersion": next,
	})
}

func (s *Server) disposeAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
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
		ProceedsAmount  string  `json:"proceedsAmount"`
		TransactionDate string  `json:"transactionDate"`
		Notes           *string `json:"notes,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	proceeds, err := platform.ParseOptionalNumeric(req.ProceedsAmount)
	if err != nil || platform.NumericToRat(proceeds).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("proceedsAmount must be >= 0"))
		return
	}
	txDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.TransactionDate) != "" {
		if d, perr := platform.ParseDate(req.TransactionDate); perr == nil {
			txDate = d
		} else {
			httpx.WriteError(w, r, httpx.BadRequest("transactionDate must be YYYY-MM-DD"))
			return
		}
	}
	next, gainLoss, err := s.repo.DisposeAndEmit(r.Context(), scope, id, rowVer, proceeds, txDate, req.Notes, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": "Disposed", "gainLossAmount": gainLoss, "rowVersion": next})
}

func (s *Server) depreciateBatch(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	var req struct {
		FiscalPeriodRef uuid.UUID `json:"fiscalPeriodRef"`
		RunDate         string    `json:"runDate"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if req.FiscalPeriodRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("fiscalPeriodRef is required"))
		return
	}
	runDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.RunDate) != "" {
		d, perr := platform.ParseDate(req.RunDate)
		if perr != nil {
			httpx.WriteError(w, r, httpx.BadRequest("runDate must be YYYY-MM-DD"))
			return
		}
		runDate = d
	}

	activeStatus := "Active"
	assets, _, err := s.repo.ListAssets(r.Context(), scope, &activeStatus, 10000, 0)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	corrID := httpx.CorrelationUUID(r)
	totalDep := new(big.Rat)
	processedCount := 0
	skippedCount := 0
	results := make([]map[string]any, 0, len(assets))

	for _, asset := range assets {
		if asset.Status != "Active" {
			skippedCount++
			continue
		}
		entry, depStr, nbvStr, nextVer, derr := s.repo.DepreciateAndEmit(
			r.Context(), scope, asset.ID, asset.RowVersion, req.FiscalPeriodRef, runDate, nil, nil, user, corrID,
		)
		if derr != nil {
			skippedCount++
			results = append(results, map[string]any{
				"assetId": asset.ID,
				"assetNo": asset.AssetNo,
				"status":  "skipped",
				"reason":  derr.Error(),
			})
			continue
		}
		if rDep, ok := new(big.Rat).SetString(depStr); ok {
			totalDep.Add(totalDep, rDep)
		}
		processedCount++
		results = append(results, map[string]any{
			"assetId":            asset.ID,
			"assetNo":            asset.AssetNo,
			"depreciationId":     entry.ID,
			"depreciationAmount": depStr,
			"netBookValue":       nbvStr,
			"rowVersion":         nextVer,
			"status":             "depreciated",
		})
	}

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, 1, map[string]any{
		"fiscalPeriodRef":   req.FiscalPeriodRef,
		"runDate":           platform.FormatDate(runDate),
		"processedCount":    processedCount,
		"skippedCount":      skippedCount,
		"totalDepreciation": totalDep.FloatString(4),
		"results":           results,
	})
}

func (s *Server) transferAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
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
		TargetOrganizationID uuid.UUID  `json:"targetOrganizationId"`
		TargetCostCenterRef  *uuid.UUID `json:"targetCostCenterRef,omitempty"`
		TransferDate         string     `json:"transferDate"`
		Reason               string     `json:"reason"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if req.TargetOrganizationID == uuid.Nil || req.TargetOrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.BadRequest("targetOrganizationId must be a valid tenant UUID"))
		return
	}
	transferDate := time.Now().UTC().Format("2006-01-02")
	if strings.TrimSpace(req.TransferDate) != "" {
		if _, perr := platform.ParseDate(req.TransferDate); perr != nil {
			httpx.WriteError(w, r, httpx.BadRequest("transferDate must be YYYY-MM-DD"))
			return
		}
		transferDate = strings.TrimSpace(req.TransferDate)
	}

	asset, err := s.repo.GetAsset(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if asset.Status == "Disposed" {
		httpx.WriteError(w, r, httpx.Unprocessable("ASSET_DISPOSED", "disposed assets cannot be transferred"))
		return
	}
	if asset.OrganizationID == req.TargetOrganizationID {
		httpx.WriteError(w, r, httpx.Unprocessable("SAME_ORGANIZATION", "targetOrganizationId must differ from current organization"))
		return
	}
	if asset.RowVersion != rowVer {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch"))
		return
	}

	nextVer := rowVer + 1
	rec := map[string]any{
		"assetId":             asset.ID,
		"assetNo":             asset.AssetNo,
		"fromOrganizationId":  asset.OrganizationID,
		"toOrganizationId":    req.TargetOrganizationID,
		"targetCostCenterRef": req.TargetCostCenterRef,
		"transferDate":        transferDate,
		"netBookValue":        platform.FormatNumeric(asset.NetBookValue, 4),
		"reason":              strings.TrimSpace(req.Reason),
		"transferredBy":       user,
		"rowVersion":          nextVer,
	}
	s.mu.Lock()
	s.transfers[asset.ID] = append(s.transfers[asset.ID], rec)
	s.mu.Unlock()

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, nextVer, rec)
}

func (s *Server) revalueAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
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
		FairValue       string `json:"fairValue"`
		RevaluationDate string `json:"revaluationDate"`
		Reason          string `json:"reason"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	fvNum, perr := platform.ParseNumeric(req.FairValue)
	if perr != nil {
		httpx.WriteError(w, r, httpx.BadRequest("fairValue must be a valid decimal string"))
		return
	}
	fvRat := platform.NumericToRat(fvNum)
	if fvRat == nil || fvRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_FAIR_VALUE", "fairValue must be >= 0"))
		return
	}
	revalDate := time.Now().UTC().Format("2006-01-02")
	if strings.TrimSpace(req.RevaluationDate) != "" {
		if _, perr := platform.ParseDate(req.RevaluationDate); perr != nil {
			httpx.WriteError(w, r, httpx.BadRequest("revaluationDate must be YYYY-MM-DD"))
			return
		}
		revalDate = strings.TrimSpace(req.RevaluationDate)
	}

	asset, err := s.repo.GetAsset(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if asset.Status != "Active" {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_STATUS", "only Active assets can be revalued or impaired"))
		return
	}
	if asset.RowVersion != rowVer {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch"))
		return
	}

	prevNBV := platform.NumericToRat(asset.NetBookValue)
	if prevNBV == nil {
		prevNBV = new(big.Rat)
	}
	delta := new(big.Rat).Sub(fvRat, prevNBV)
	revalType := "NoChange"
	if delta.Sign() > 0 {
		revalType = "RevaluationSurplus"
	} else if delta.Sign() < 0 {
		revalType = "ImpairmentLoss"
	}

	nextVer := rowVer + 1
	rec := map[string]any{
		"assetId":              asset.ID,
		"assetNo":              asset.AssetNo,
		"previousNetBookValue": prevNBV.FloatString(4),
		"newFairValue":         fvRat.FloatString(4),
		"revaluationDelta":     delta.FloatString(4),
		"revaluationType":      revalType,
		"revaluationDate":      revalDate,
		"reason":               strings.TrimSpace(req.Reason),
		"revaluedBy":           user,
		"rowVersion":           nextVer,
	}
	s.mu.Lock()
	s.revaluations[asset.ID] = append(s.revaluations[asset.ID], rec)
	s.mu.Unlock()

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, nextVer, rec)
}
