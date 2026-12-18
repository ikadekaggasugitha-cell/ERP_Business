package repository

import (
	"context"
	"math/big"
	"sort"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// loadSplitRules returns account_id -> clearing_account_id for the organization's
// active document split rules.
func loadSplitRules(ctx context.Context, q *gldb.Queries, orgID uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := q.ListActiveDocumentSplitRules(ctx, orgID)
	if err != nil {
		return nil, err
	}
	rules := make(map[uuid.UUID]uuid.UUID, len(rows))
	for _, r := range rows {
		rules[r.AccountID] = r.ClearingAccountID
	}
	return rules, nil
}

func splitUnbalancedError(field, issue string) error {
	return httpx.Unprocessable("GL_SPLIT_UNBALANCED",
		"jurnal tidak seimbang per Profit Center setelah document splitting",
		httpx.Detail{Field: field, Issue: issue})
}

func bucketKey(pc *uuid.UUID) uuid.UUID {
	if pc == nil || *pc == uuid.Nil {
		return uuid.Nil
	}
	return *pc
}

func pcPointer(pc uuid.UUID) *uuid.UUID {
	if pc == uuid.Nil {
		return nil
	}
	v := pc
	return &v
}

func signedAmount(l gldb.CreateJournalLineParams) *big.Rat {
	return new(big.Rat).Sub(
		platform.NumericToRat(l.DebitAmount),
		platform.NumericToRat(l.CreditAmount),
	)
}

func roundRat4(r *big.Rat) *big.Rat {
	n, err := platform.ParseNumeric(r.FloatString(4))
	if err != nil {
		return new(big.Rat)
	}
	return platform.NumericToRat(n)
}

// allocateParts splits total across weighted buckets at 4-decimal precision.
// Rounding remainder is assigned to remBucket so the parts always sum to total.
func allocateParts(total *big.Rat, weights map[uuid.UUID]*big.Rat, buckets []uuid.UUID, remBucket uuid.UUID) map[uuid.UUID]*big.Rat {
	parts := make(map[uuid.UUID]*big.Rat, len(weights))
	sum := new(big.Rat)
	for _, pc := range buckets {
		if pc == remBucket {
			continue
		}
		part := roundRat4(new(big.Rat).Mul(total, weights[pc]))
		parts[pc] = part
		sum.Add(sum, part)
	}
	parts[remBucket] = new(big.Rat).Sub(total, sum)
	return parts
}

// splitLines implements BR-S4-001: a journal touching more than one Profit Center
// has its ruled balance-sheet accounts allocated proportionally to the per-Profit-Center
// net of the remaining lines. Per-Profit-Center rounding residuals are balanced with
// a zero-balance clearing line. Journals with fewer than two Profit Centers pass through.
func splitLines(lines []gldb.CreateJournalLineParams, rules map[uuid.UUID]uuid.UUID) ([]gldb.CreateJournalLineParams, error) {
	pcs := make(map[uuid.UUID]struct{})
	for _, l := range lines {
		if pc := bucketKey(l.ProfitCenterID); pc != uuid.Nil {
			pcs[pc] = struct{}{}
		}
	}
	if len(pcs) < 2 {
		return lines, nil
	}

	ordered := make([]gldb.CreateJournalLineParams, len(lines))
	copy(ordered, lines)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].LineNo < ordered[j].LineNo })

	basis := make(map[uuid.UUID]*big.Rat)
	totalAbs := new(big.Rat)
	firstClearing := uuid.Nil
	for _, l := range ordered {
		clearing, eligible := rules[l.AccountID]
		if eligible {
			// shortcut: one zero-balance clearing account per document (first matched
			// rule); split per clearing account when rules start diverging.
			if firstClearing == uuid.Nil {
				firstClearing = clearing
			}
			continue
		}
		pc := bucketKey(l.ProfitCenterID)
		if basis[pc] == nil {
			basis[pc] = new(big.Rat)
		}
		basis[pc].Add(basis[pc], signedAmount(l))
	}

	buckets := make([]uuid.UUID, 0, len(basis))
	for pc, net := range basis {
		buckets = append(buckets, pc)
		totalAbs.Add(totalAbs, new(big.Rat).Abs(net))
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i].String() < buckets[j].String() })

	weights := make(map[uuid.UUID]*big.Rat, len(buckets))
	allocBuckets := make([]uuid.UUID, 0, len(buckets))
	var remBucket uuid.UUID
	var remWeight *big.Rat
	if totalAbs.Sign() > 0 {
		for _, pc := range buckets {
			net := basis[pc]
			if net.Sign() == 0 {
				continue
			}
			w := new(big.Rat).Quo(new(big.Rat).Abs(net), totalAbs)
			weights[pc] = w
			allocBuckets = append(allocBuckets, pc)
			if remWeight == nil || w.Cmp(remWeight) > 0 {
				remBucket, remWeight = pc, w
			}
		}
	}

	zeroNum, _ := platform.ParseNumeric("0")
	out := make([]gldb.CreateJournalLineParams, 0, len(ordered))
	for _, l := range ordered {
		if _, eligible := rules[l.AccountID]; !eligible || len(weights) == 0 {
			out = append(out, l)
			continue
		}
		baseParts := allocateParts(signedAmount(l), weights, allocBuckets, remBucket)
		fnParts := allocateParts(platform.NumericToRat(l.FunctionalAmount), weights, allocBuckets, remBucket)
		for _, pc := range allocBuckets {
			base := baseParts[pc]
			if base.Sign() == 0 {
				continue
			}
			split := l
			split.ProfitCenterID = pcPointer(pc)
			split.DebitAmount = zeroNum
			split.CreditAmount = zeroNum
			if base.Sign() > 0 {
				num, err := platform.RatToNumeric(base, 4)
				if err != nil {
					return nil, err
				}
				split.DebitAmount = num
			} else {
				num, err := platform.RatToNumeric(new(big.Rat).Neg(base), 4)
				if err != nil {
					return nil, err
				}
				split.CreditAmount = num
			}
			fnNum, err := platform.RatToNumeric(fnParts[pc], 4)
			if err != nil {
				return nil, err
			}
			split.FunctionalAmount = fnNum
			out = append(out, split)
		}
	}

	baseNet := make(map[uuid.UUID]*big.Rat)
	for _, l := range out {
		pc := bucketKey(l.ProfitCenterID)
		if baseNet[pc] == nil {
			baseNet[pc] = new(big.Rat)
		}
		baseNet[pc].Add(baseNet[pc], signedAmount(l))
	}

	clearBuckets := make([]uuid.UUID, 0, len(baseNet))
	for pc, net := range baseNet {
		if net.Sign() != 0 {
			clearBuckets = append(clearBuckets, pc)
		}
	}
	sort.Slice(clearBuckets, func(i, j int) bool { return clearBuckets[i].String() < clearBuckets[j].String() })

	tpl := ordered[0]
	for _, pc := range clearBuckets {
		net := baseNet[pc]
		if firstClearing == uuid.Nil {
			return nil, splitUnbalancedError("profitCenterId",
				"profitCenter="+pcLabel(pc)+", net="+net.FloatString(4))
		}
		clr := gldb.CreateJournalLineParams{
			OrganizationID: tpl.OrganizationID,
			JournalEntryID: tpl.JournalEntryID,
			PostingDate:    tpl.PostingDate,
			AccountID:      firstClearing,
			ProfitCenterID: pcPointer(pc),
			DebitAmount:    zeroNum,
			CreditAmount:   zeroNum,
			CreatedBy:      tpl.CreatedBy,
		}
		amount := new(big.Rat).Abs(net)
		num, err := platform.RatToNumeric(amount, 4)
		if err != nil {
			return nil, err
		}
		if net.Sign() > 0 {
			clr.CreditAmount = num
		} else {
			clr.DebitAmount = num
		}
		// Clearing only absorbs 4-decimal rounding drift (sums to zero across buckets),
		// so mirroring the base residual keeps total functional debit == credit.
		clr.FunctionalAmount = num
		out = append(out, clr)
	}

	for i := range out {
		out[i].LineNo = int32(i + 1)
	}
	return out, nil
}

func pcLabel(pc uuid.UUID) string {
	if pc == uuid.Nil {
		return "unassigned"
	}
	return pc.String()
}

// validateProfitCenterBalance enforces BR-S4-001 at posting time: multi-Profit-Center
// journals must net to zero within every Profit Center.
func validateProfitCenterBalance(lines []gldb.ListJournalLinesRow) error {
	pcs := make(map[uuid.UUID]struct{})
	for _, l := range lines {
		if pc := bucketKey(l.ProfitCenterID); pc != uuid.Nil {
			pcs[pc] = struct{}{}
		}
	}
	if len(pcs) < 2 {
		return nil
	}
	nets := make(map[uuid.UUID]*big.Rat)
	for _, l := range lines {
		pc := bucketKey(l.ProfitCenterID)
		if nets[pc] == nil {
			nets[pc] = new(big.Rat)
		}
		net := new(big.Rat).Sub(
			platform.NumericToRat(l.DebitAmount),
			platform.NumericToRat(l.CreditAmount),
		)
		nets[pc].Add(nets[pc], net)
	}
	keys := make([]uuid.UUID, 0, len(nets))
	for pc := range nets {
		keys = append(keys, pc)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	for _, pc := range keys {
		if nets[pc].Sign() != 0 {
			return splitUnbalancedError("profitCenterId",
				"profitCenter="+pcLabel(pc)+", net="+nets[pc].FloatString(4))
		}
	}
	return nil
}
