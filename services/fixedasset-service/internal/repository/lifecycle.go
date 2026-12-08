package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/fadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// ComputeMonthlyDepreciation calculates exact monthly depreciation using *big.Rat,
// capped so netBookValue never drops below salvageValue.
func ComputeMonthlyDepreciation(method string, cost, salvage, currentNBV *big.Rat, usefulLifeMonths int32) (*big.Rat, *big.Rat, error) {
	return ComputeMonthlyDepreciationWithUnits(method, cost, salvage, currentNBV, usefulLifeMonths, nil, nil)
}

// ComputeMonthlyDepreciationWithUnits calculates exact depreciation for StraightLine,
// DecliningBalance, or UnitsOfProduction (using unitsProduced / totalEstimatedUnits when provided).
func ComputeMonthlyDepreciationWithUnits(method string, cost, salvage, currentNBV *big.Rat, usefulLifeMonths int32, unitsProduced, totalEstimatedUnits *big.Rat) (*big.Rat, *big.Rat, error) {
	if usefulLifeMonths <= 0 {
		return nil, nil, httpx.Unprocessable("INVALID_LIFE", "usefulLifeMonths must be > 0")
	}
	if cost == nil || salvage == nil || currentNBV == nil {
		return nil, nil, httpx.Unprocessable("INVALID_AMOUNT", "asset monetary amounts must be valid")
	}
	remaining := new(big.Rat).Sub(currentNBV, salvage)
	if remaining.Sign() <= 0 {
		return big.NewRat(0, 1), new(big.Rat).Set(currentNBV), nil
	}
	life := big.NewRat(int64(usefulLifeMonths), 1)
	var dep *big.Rat
	switch method {
	case "StraightLine":
		depreciable := new(big.Rat).Sub(cost, salvage)
		if depreciable.Sign() <= 0 {
			return big.NewRat(0, 1), new(big.Rat).Set(currentNBV), nil
		}
		dep = new(big.Rat).Quo(depreciable, life)
	case "DecliningBalance":
		// Double-declining monthly rate = 2 / usefulLifeMonths
		dep = new(big.Rat).Quo(new(big.Rat).Mul(currentNBV, big.NewRat(2, 1)), life)
	case "UnitsOfProduction":
		depreciable := new(big.Rat).Sub(cost, salvage)
		if depreciable.Sign() <= 0 {
			return big.NewRat(0, 1), new(big.Rat).Set(currentNBV), nil
		}
		if unitsProduced != nil && totalEstimatedUnits != nil && totalEstimatedUnits.Sign() > 0 {
			if unitsProduced.Sign() < 0 {
				return nil, nil, httpx.Unprocessable("INVALID_UNITS", "unitsProduced must be >= 0")
			}
			dep = new(big.Rat).Quo(new(big.Rat).Mul(depreciable, unitsProduced), totalEstimatedUnits)
		} else {
			dep = new(big.Rat).Quo(depreciable, life)
		}
	default:
		return nil, nil, httpx.Unprocessable("INVALID_METHOD", "unsupported depreciation method")
	}
	if dep.Cmp(remaining) > 0 {
		dep = remaining
	}
	newNBV := new(big.Rat).Sub(currentNBV, dep)
	return dep, newNBV, nil
}

func (r *FixedAssetRepository) CapitalizeAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, txDate pgtype.Date, actor, corr uuid.UUID) (int32, error) {
	var newVer int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "only Draft fixed asset can be capitalized")
		}
		newVer, e = q.TransitionFixedAsset(ctx, fadb.TransitionFixedAssetParams{
			ID: id, RowVersion: rowVer, Status: "Active", NetBookValue: a.AcquisitionCost, UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		if e != nil {
			return e
		}
		if _, e = q.CreateAssetTransaction(ctx, fadb.CreateAssetTransactionParams{
			OrganizationID: a.OrganizationID, FixedAssetID: a.ID, TransactionType: "Capitalization",
			TransactionDate: txDate, Amount: a.AcquisitionCost, CreatedBy: actor,
		}); e != nil {
			return e
		}
		return emit(ctx, q, "FixedAsset", "fixedasset.asset.acquired", a.ID, a.OrganizationID, corr, map[string]any{
			"assetNo": a.AssetNo, "reference": a.AssetNo, "amount": platform.FormatNumeric(a.AcquisitionCost, 4),
			"assetAccountId": a.AssetAccountID.String(),
		})
	})
	return newVer, httpx.MapDBError(err, "")
}

func (r *FixedAssetRepository) DepreciateAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, fiscalPeriodRef uuid.UUID, runDate pgtype.Date, unitsProduced, totalEstimatedUnits *big.Rat, actor, corr uuid.UUID) (fadb.CreateDepreciationEntryRow, string, string, int32, error) {
	var entryRow fadb.CreateDepreciationEntryRow
	var depStr, nbvStr string
	var newVer int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status != "Active" {
			return httpx.Conflict("INVALID_STATE", "only Active fixed asset can be depreciated")
		}
		costRat := platform.NumericToRat(a.AcquisitionCost)
		salvRat := platform.NumericToRat(a.SalvageValue)
		nbvRat := platform.NumericToRat(a.NetBookValue)
		depRat, newNBVRat, e := ComputeMonthlyDepreciationWithUnits(a.DepreciationMethod, costRat, salvRat, nbvRat, a.UsefulLifeMonths, unitsProduced, totalEstimatedUnits)
		if e != nil {
			return e
		}
		if depRat.Sign() <= 0 {
			return httpx.Unprocessable("FULLY_DEPRECIATED", "fixed asset is already fully depreciated")
		}
		accumRat := new(big.Rat).Sub(costRat, newNBVRat)
		depNum, _ := platform.RatToNumeric(depRat, 4)
		accumNum, _ := platform.RatToNumeric(accumRat, 4)
		newNBVNum, _ := platform.RatToNumeric(newNBVRat, 4)
		depStr = platform.FormatNumeric(depNum, 4)
		nbvStr = platform.FormatNumeric(newNBVNum, 4)

		newVer, e = q.TransitionFixedAsset(ctx, fadb.TransitionFixedAssetParams{
			ID: a.ID, RowVersion: rowVer, Status: "Active", NetBookValue: newNBVNum, UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		if e != nil {
			return e
		}
		glRef := "FA-DEP-" + a.AssetNo
		entryRow, e = q.CreateDepreciationEntry(ctx, fadb.CreateDepreciationEntryParams{
			OrganizationID: a.OrganizationID, FixedAssetID: a.ID, FiscalPeriodRef: fiscalPeriodRef,
			DepreciationAmount: depNum, AccumulatedDepreciation: accumNum, NetBookValue: newNBVNum,
			IsPosted: true, GlJournalRef: &glRef, RunDate: runDate, CreatedBy: actor,
		})
		if e != nil {
			return e
		}
		return emit(ctx, q, "FixedAsset", "fixedasset.depreciation.posted", a.ID, a.OrganizationID, corr, map[string]any{
			"assetNo": a.AssetNo, "reference": glRef, "fiscalPeriodId": fiscalPeriodRef.String(),
			"amount": depStr, "netBookValue": nbvStr,
			"expenseAccountId": a.DepreciationExpenseAccountID.String(),
			"accumAccountId":   a.AccumDepreciationAccountID.String(),
		})
	})
	return entryRow, depStr, nbvStr, newVer, httpx.MapDBError(err, "depreciation already posted for this period")
}

func (r *FixedAssetRepository) DisposeAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, proceeds pgtype.Numeric, txDate pgtype.Date, notes *string, actor, corr uuid.UUID) (int32, string, error) {
	var newVer int32
	var gainLossStr string
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status != "Active" {
			return httpx.Conflict("INVALID_STATE", "only Active fixed asset can be disposed")
		}
		zeroNum, _ := platform.ParseNumeric("0.0000")
		glRat := new(big.Rat).Sub(platform.NumericToRat(proceeds), platform.NumericToRat(a.NetBookValue))
		glNum, _ := platform.RatToNumeric(glRat, 4)
		gainLossStr = platform.FormatNumeric(glNum, 4)

		newVer, e = q.TransitionFixedAsset(ctx, fadb.TransitionFixedAssetParams{
			ID: a.ID, RowVersion: rowVer, Status: "Disposed", NetBookValue: zeroNum, UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		if e != nil {
			return e
		}
		if _, e = q.CreateAssetTransaction(ctx, fadb.CreateAssetTransactionParams{
			OrganizationID: a.OrganizationID, FixedAssetID: a.ID, TransactionType: "Disposal",
			TransactionDate: txDate, Amount: proceeds, GainLossAmount: glNum, Notes: notes, CreatedBy: actor,
		}); e != nil {
			return e
		}
		proceedsStr := platform.FormatNumeric(proceeds, 4)
		nbvStr := platform.FormatNumeric(a.NetBookValue, 4)
		costStr := platform.FormatNumeric(a.AcquisitionCost, 4)
		amtStr := proceedsStr
		if platform.NumericToRat(proceeds).Sign() <= 0 {
			if platform.NumericToRat(a.NetBookValue).Sign() > 0 {
				amtStr = nbvStr
			} else {
				amtStr = costStr
			}
		}
		return emit(ctx, q, "FixedAsset", "fixedasset.asset.disposed", a.ID, a.OrganizationID, corr, map[string]any{
			"assetNo":         a.AssetNo,
			"reference":       "FA-DISP-" + a.AssetNo,
			"amount":          amtStr,
			"proceedsAmount":  proceedsStr,
			"acquisitionCost": costStr,
			"netBookValue":    nbvStr,
			"gainLossAmount":  gainLossStr,
			"assetAccountId":  a.AssetAccountID.String(),
			"accumAccountId":  a.AccumDepreciationAccountID.String(),
		})
	})
	return newVer, gainLossStr, httpx.MapDBError(err, "")
}

type AssetTransferResult struct {
	AssetID             uuid.UUID  `json:"assetId"`
	AssetNo             string     `json:"assetNo"`
	FromOrganizationID  uuid.UUID  `json:"fromOrganizationId"`
	ToOrganizationID    uuid.UUID  `json:"toOrganizationId"`
	TargetCostCenterRef *uuid.UUID `json:"targetCostCenterRef,omitempty"`
	TransferDate        string     `json:"transferDate"`
	NetBookValue        string     `json:"netBookValue"`
	Reason              string     `json:"reason,omitempty"`
	TransferredBy       uuid.UUID  `json:"transferredBy"`
	RowVersion          int32      `json:"rowVersion"`
}

type AssetRevaluationResult struct {
	AssetID              uuid.UUID `json:"assetId"`
	AssetNo              string    `json:"assetNo"`
	PreviousNetBookValue string    `json:"previousNetBookValue"`
	NewFairValue         string    `json:"newFairValue"`
	RevaluationDelta     string    `json:"revaluationDelta"`
	RevaluationType      string    `json:"revaluationType"`
	RevaluationDate      string    `json:"revaluationDate"`
	Reason               string    `json:"reason,omitempty"`
	RevaluedBy           uuid.UUID `json:"revaluedBy"`
	RowVersion           int32     `json:"rowVersion"`
}

func (r *FixedAssetRepository) TransferAssetAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVer int32,
	targetFinOrg uuid.UUID,
	targetCostCenter *uuid.UUID,
	txDate pgtype.Date,
	reason string,
	actor, corr uuid.UUID,
) (AssetTransferResult, error) {
	var out AssetTransferResult
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status == "Disposed" {
			return httpx.Unprocessable("ASSET_DISPOSED", "disposed assets cannot be transferred")
		}
		if a.FinancialOrganizationRef == targetFinOrg && a.OrganizationID == targetFinOrg {
			return httpx.Unprocessable("SAME_ORGANIZATION", "targetOrganizationId must differ from current organization")
		}
		if a.RowVersion != rowVer {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}

		newVer, e := q.UpdateFixedAssetTransfer(ctx, fadb.UpdateFixedAssetTransferParams{
			ID:                       a.ID,
			RowVersion:               rowVer,
			FinancialOrganizationRef: targetFinOrg,
			CostCenterRef:            targetCostCenter,
			UpdatedBy:                &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		if e != nil {
			return e
		}

		fromRef := a.FinancialOrganizationRef
		toRef := targetFinOrg
		var notesPtr *string
		if reason != "" {
			notesPtr = &reason
		}
		if _, e = q.CreateAssetTransaction(ctx, fadb.CreateAssetTransactionParams{
			OrganizationID:               a.OrganizationID,
			FixedAssetID:                 a.ID,
			TransactionType:              "Transfer",
			TransactionDate:              txDate,
			Amount:                       a.NetBookValue,
			FromFinancialOrganizationRef: &fromRef,
			ToFinancialOrganizationRef:   &toRef,
			Notes:                        notesPtr,
			CreatedBy:                    actor,
		}); e != nil {
			return e
		}

		nbvStr := platform.FormatNumeric(a.NetBookValue, 4)
		txDateStr := platform.FormatDate(txDate)
		out = AssetTransferResult{
			AssetID:             a.ID,
			AssetNo:             a.AssetNo,
			FromOrganizationID:  fromRef,
			ToOrganizationID:    toRef,
			TargetCostCenterRef: targetCostCenter,
			TransferDate:        txDateStr,
			NetBookValue:        nbvStr,
			Reason:              reason,
			TransferredBy:       actor,
			RowVersion:          newVer,
		}
		return emit(ctx, q, "FixedAsset", "fixedasset.asset.transferred", a.ID, a.OrganizationID, corr, map[string]any{
			"assetNo":            a.AssetNo,
			"fromOrganizationId": fromRef.String(),
			"toOrganizationId":   toRef.String(),
			"transferDate":       txDateStr,
			"netBookValue":       nbvStr,
		})
	})
	return out, httpx.MapDBError(err, "")
}

func (r *FixedAssetRepository) RevalueAssetAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVer int32,
	fairValue pgtype.Numeric,
	txDate pgtype.Date,
	reason string,
	actor, corr uuid.UUID,
) (AssetRevaluationResult, error) {
	var out AssetRevaluationResult
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status != "Active" {
			return httpx.Unprocessable("INVALID_STATUS", "only Active assets can be revalued or impaired")
		}
		if a.RowVersion != rowVer {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}

		prevNBV := platform.NumericToRat(a.NetBookValue)
		if prevNBV == nil {
			prevNBV = new(big.Rat)
		}
		fvRat := platform.NumericToRat(fairValue)
		deltaRat := new(big.Rat).Sub(fvRat, prevNBV)
		deltaNum, _ := platform.RatToNumeric(deltaRat, 4)

		txType := "Revaluation"
		revalType := "NoChange"
		if deltaRat.Sign() > 0 {
			revalType = "RevaluationSurplus"
		} else if deltaRat.Sign() < 0 {
			txType = "Impairment"
			revalType = "ImpairmentLoss"
		}

		newVer, e := q.UpdateFixedAssetRevaluation(ctx, fadb.UpdateFixedAssetRevaluationParams{
			ID:           a.ID,
			RowVersion:   rowVer,
			NetBookValue: fairValue,
			UpdatedBy:    &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		if e != nil {
			return e
		}

		var notesPtr *string
		if reason != "" {
			notesPtr = &reason
		}
		if _, e = q.CreateAssetTransaction(ctx, fadb.CreateAssetTransactionParams{
			OrganizationID:  a.OrganizationID,
			FixedAssetID:    a.ID,
			TransactionType: txType,
			TransactionDate: txDate,
			Amount:          fairValue,
			GainLossAmount:  deltaNum,
			Notes:           notesPtr,
			CreatedBy:       actor,
		}); e != nil {
			return e
		}

		revalDateStr := platform.FormatDate(txDate)
		out = AssetRevaluationResult{
			AssetID:              a.ID,
			AssetNo:              a.AssetNo,
			PreviousNetBookValue: prevNBV.FloatString(4),
			NewFairValue:         fvRat.FloatString(4),
			RevaluationDelta:     deltaRat.FloatString(4),
			RevaluationType:      revalType,
			RevaluationDate:      revalDateStr,
			Reason:               reason,
			RevaluedBy:           actor,
			RowVersion:           newVer,
		}
		return emit(ctx, q, "FixedAsset", "fixedasset.asset.revalued", a.ID, a.OrganizationID, corr, map[string]any{
			"assetNo":          a.AssetNo,
			"revaluationType":  revalType,
			"newFairValue":     out.NewFairValue,
			"revaluationDelta": out.RevaluationDelta,
			"revaluationDate":  revalDateStr,
		})
	})
	return out, httpx.MapDBError(err, "")
}
