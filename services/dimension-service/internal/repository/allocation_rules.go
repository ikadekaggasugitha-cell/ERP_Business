package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math/big"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/dimension-service/internal/dimensiondb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type rawTarget struct {
	CostCenterID uuid.UUID `json:"costCenterId"`
	Percentage   string    `json:"percentage"`
}

func validateTargetCostCentersExist(ctx context.Context, q *dimensiondb.Queries, rawTargets []byte) error {
	var targets []rawTarget
	if err := json.Unmarshal(rawTargets, &targets); err != nil {
		return httpx.BadRequest("invalid allocation targets JSON")
	}
	for _, t := range targets {
		cc, e := q.GetCostCenter(ctx, t.CostCenterID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Unprocessable("TARGET_NOT_FOUND", "target cost center "+t.CostCenterID.String()+" not found")
		}
		if e != nil {
			return e
		}
		if cc.Status == "Closed" {
			return httpx.Unprocessable("TARGET_CLOSED", "target cost center "+cc.Code+" is closed")
		}
	}
	return nil
}

// ComputeDistributions splits totalAmount across targets using exact *big.Rat math
// and assigns any rounding remainder to the final target so sum(shares) == totalAmount.
func ComputeDistributions(rawTargets []byte, totalAmount string) []map[string]any {
	amtNum, err := platform.ParseNumeric(totalAmount)
	if err != nil {
		return []map[string]any{}
	}
	amtRat := platform.NumericToRat(amtNum)
	var targets []rawTarget
	if err := json.Unmarshal(rawTargets, &targets); err != nil {
		log.Printf("WARN: invalid allocation rule targets JSON: %v", err)
		return []map[string]any{}
	}
	if len(targets) == 0 {
		return []map[string]any{}
	}
	hundred := big.NewRat(100, 1)
	distributions := make([]map[string]any, 0, len(targets))
	allocatedSum := new(big.Rat)
	for i, t := range targets {
		var shareNumStr string
		if i == len(targets)-1 {
			rem := new(big.Rat).Sub(amtRat, allocatedSum)
			remNum, _ := platform.RatToNumeric(rem, 4)
			shareNumStr = platform.FormatNumeric(remNum, 4)
		} else {
			pct, _ := new(big.Rat).SetString(strings.TrimSpace(t.Percentage))
			if pct == nil {
				pct = new(big.Rat)
			}
			share := new(big.Rat).Quo(new(big.Rat).Mul(amtRat, pct), hundred)
			shareNum, _ := platform.RatToNumeric(share, 4)
			allocatedSum.Add(allocatedSum, platform.NumericToRat(shareNum))
			shareNumStr = platform.FormatNumeric(shareNum, 4)
		}
		distributions = append(distributions, map[string]any{
			"costCenterId": t.CostCenterID,
			"percentage":   t.Percentage,
			"amount":       shareNumStr,
		})
	}
	return distributions
}

func (r *DimensionRepository) CreateAllocationRule(ctx context.Context, scope []uuid.UUID, arg dimensiondb.CreateAllocationRuleParams, corr uuid.UUID) (dimensiondb.CreateAllocationRuleRow, error) {
	var out dimensiondb.CreateAllocationRuleRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetCostCenter(ctx, arg.SourceCostCenterID); errors.Is(e, pgx.ErrNoRows) {
			return httpx.Unprocessable("SOURCE_NOT_FOUND", "source cost center not found")
		} else if e != nil {
			return e
		}
		if e := validateTargetCostCentersExist(ctx, q, arg.Targets); e != nil {
			return e
		}
		var e error
		if out, e = q.CreateAllocationRule(ctx, arg); e != nil {
			return e
		}
		return emit(ctx, q, "AllocationRule", "dimension.allocation_rule.upserted", out.ID, arg.OrganizationID, corr,
			map[string]any{"name": arg.Name, "sourceCostCenterId": arg.SourceCostCenterID.String(), "basis": arg.AllocationBasis})
	})
	if err != nil {
		return out, httpx.MapDBError(err, "")
	}
	return out, nil
}

func (r *DimensionRepository) GetAllocationRule(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (dimensiondb.CcCostAllocationRule, error) {
	var out dimensiondb.CcCostAllocationRule
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetAllocationRule(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("allocation rule not found")
		}
		return e
	})
	return out, err
}

func (r *DimensionRepository) ListAllocationRules(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]dimensiondb.CcCostAllocationRule, int64, error) {
	var rows []dimensiondb.CcCostAllocationRule
	var total int64
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountAllocationRules(ctx); e != nil {
			return e
		}
		rows, e = q.ListAllocationRules(ctx, dimensiondb.ListAllocationRulesParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *DimensionRepository) UpdateAllocationRule(ctx context.Context, scope []uuid.UUID, arg dimensiondb.UpdateAllocationRuleParams, corr uuid.UUID) (int32, error) {
	var ver int32
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if e := validateTargetCostCentersExist(ctx, q, arg.Targets); e != nil {
			return e
		}
		var e error
		ver, e = q.UpdateAllocationRule(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return staleOrNotFound("allocation rule")
		}
		if e != nil {
			return e
		}
		return emit(ctx, q, "AllocationRule", "dimension.allocation_rule.upserted", arg.ID, scope[0], corr,
			map[string]any{"name": arg.Name, "basis": arg.AllocationBasis, "isActive": arg.IsActive})
	})
	if err != nil {
		return 0, httpx.MapDBError(err, "")
	}
	return ver, nil
}

func (r *DimensionRepository) DeleteAllocationRule(ctx context.Context, scope []uuid.UUID, arg dimensiondb.DeleteAllocationRuleParams) error {
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		n, e := r.q.WithTx(tx).DeleteAllocationRule(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return staleOrNotFound("allocation rule")
		}
		return nil
	})
	if err != nil {
		return httpx.MapDBError(err, "")
	}
	return nil
}

func (r *DimensionRepository) ExecuteAllocationRule(ctx context.Context, scope []uuid.UUID, ruleID uuid.UUID, amount string, fiscalPeriodID *uuid.UUID, corr uuid.UUID) (dimensiondb.CcCostAllocationRule, error) {
	var rule dimensiondb.CcCostAllocationRule
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		rule, e = q.GetAllocationRule(ctx, ruleID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("allocation rule not found")
		}
		if e != nil {
			return e
		}
		if !rule.IsActive {
			return httpx.Conflict("RULE_INACTIVE", "allocation rule is inactive")
		}
		distributions := ComputeDistributions(rule.Targets, amount)
		payload := map[string]any{
			"ruleId":             rule.ID.String(),
			"name":               rule.Name,
			"sourceCostCenterId": rule.SourceCostCenterID.String(),
			"allocationBasis":    rule.AllocationBasis,
			"amount":             amount,
			"targets":            json.RawMessage(rule.Targets),
			"distributions":      distributions,
		}
		if fiscalPeriodID != nil {
			payload["fiscalPeriodId"] = fiscalPeriodID.String()
		}
		return emit(ctx, q, "AllocationRule", "dimension.allocation_rule.executed", rule.ID, rule.OrganizationID, corr, payload)
	})
	if err != nil {
		return rule, httpx.MapDBError(err, "")
	}
	return rule, nil
}
