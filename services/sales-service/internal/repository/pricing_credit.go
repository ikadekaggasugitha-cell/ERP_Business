package repository

import (
	"context"
	"errors"
	"math/big"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type PricingConditionDTO struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	ConditionType string `json:"conditionType"`
	CustomerID    string `json:"customerId,omitempty"`
	ItemID        string `json:"itemId,omitempty"`
	MinQty        string `json:"minQty"`
	Value         string `json:"value"`
	Priority      int32  `json:"priority"`
	ValidFrom     string `json:"validFrom,omitempty"`
	ValidTo       string `json:"validTo,omitempty"`
	IsActive      bool   `json:"isActive"`
	RowVersion    int32  `json:"rowVersion"`
}

type CreatePricingConditionInput struct {
	OrganizationID uuid.UUID
	Code           string
	Name           string
	ConditionType  string
	CustomerID     *uuid.UUID
	ItemID         *uuid.UUID
	MinQty         pgtype.Numeric
	Value          pgtype.Numeric
	Priority       int32
	ValidFrom      pgtype.Date
	ValidTo        pgtype.Date
	IsActive       bool
	CreatedBy      uuid.UUID
}

type PricePreviewLineInput struct {
	LineNo    int32
	ItemID    uuid.UUID
	OrderQty  pgtype.Numeric
	UnitPrice pgtype.Numeric
}

type PricePreviewLineResult struct {
	LineNo            int32    `json:"lineNo"`
	ItemID            string   `json:"itemId"`
	GrossAmount       string   `json:"grossAmount"`
	DiscountAmount    string   `json:"discountAmount"`
	TaxAmount         string   `json:"taxAmount"`
	NetAmount         string   `json:"netAmount"`
	AppliedConditions []string `json:"appliedConditions"`
}

type PricePreviewResult struct {
	GrossTotal    string                   `json:"grossTotal"`
	DiscountTotal string                   `json:"discountTotal"`
	TaxTotal      string                   `json:"taxTotal"`
	NetTotal      string                   `json:"netTotal"`
	Lines         []PricePreviewLineResult `json:"lines"`
}

func ratToZeroIfNeg(r *big.Rat) *big.Rat {
	if r == nil || r.Sign() < 0 {
		return new(big.Rat)
	}
	return new(big.Rat).Set(r)
}

func EvaluateLinePricing(customerID, itemID uuid.UUID, qtyNum, priceNum pgtype.Numeric, conds []salesdb.SoPricingCondition) PricePreviewLineResult {
	qtyRat := ratToZeroIfNeg(platform.NumericToRat(qtyNum))
	priceRat := ratToZeroIfNeg(platform.NumericToRat(priceNum))
	gross := new(big.Rat).Mul(qtyRat, priceRat)
	discount := new(big.Rat)
	surcharge := new(big.Rat)
	tax := new(big.Rat)
	applied := make([]string, 0)
	hundred := big.NewRat(100, 1)

	for _, c := range conds {
		if !c.IsActive {
			continue
		}
		if c.CustomerID != nil && *c.CustomerID != customerID {
			continue
		}
		if c.ItemID != nil && *c.ItemID != itemID {
			continue
		}
		minQty := ratToZeroIfNeg(platform.NumericToRat(c.MinQty))
		if qtyRat.Cmp(minQty) < 0 {
			continue
		}
		val := ratToZeroIfNeg(platform.NumericToRat(c.Value))
		switch c.ConditionType {
		case "DISCOUNT_PCT":
			subBase := new(big.Rat).Sub(gross, discount)
			if subBase.Sign() < 0 {
				subBase = new(big.Rat)
			}
			amt := new(big.Rat).Mul(subBase, new(big.Rat).Quo(val, hundred))
			discount.Add(discount, amt)
			applied = append(applied, c.Code)
		case "DISCOUNT_AMT":
			discount.Add(discount, val)
			applied = append(applied, c.Code)
		case "SURCHARGE_PCT":
			subBase := new(big.Rat).Sub(gross, discount)
			if subBase.Sign() < 0 {
				subBase = new(big.Rat)
			}
			amt := new(big.Rat).Mul(subBase, new(big.Rat).Quo(val, hundred))
			surcharge.Add(surcharge, amt)
			applied = append(applied, c.Code)
		case "TAX_PCT":
			taxBase := new(big.Rat).Add(new(big.Rat).Sub(gross, discount), surcharge)
			if taxBase.Sign() < 0 {
				taxBase = new(big.Rat)
			}
			amt := new(big.Rat).Mul(taxBase, new(big.Rat).Quo(val, hundred))
			tax.Add(tax, amt)
			applied = append(applied, c.Code)
		}
	}

	if discount.Cmp(gross) > 0 {
		discount.Set(gross)
	}
	net := new(big.Rat).Sub(gross, discount)
	net.Add(net, surcharge)
	net.Add(net, tax)

	return PricePreviewLineResult{
		ItemID:            itemID.String(),
		GrossAmount:       gross.FloatString(4),
		DiscountAmount:    discount.FloatString(4),
		TaxAmount:         tax.FloatString(4),
		NetAmount:         net.FloatString(4),
		AppliedConditions: applied,
	}
}

func toPricingConditionDTO(c salesdb.SoPricingCondition) PricingConditionDTO {
	var custStr, itemStr, vfStr, vtStr string
	if c.CustomerID != nil {
		custStr = c.CustomerID.String()
	}
	if c.ItemID != nil {
		itemStr = c.ItemID.String()
	}
	if c.ValidFrom.Valid {
		vfStr = platform.FormatDate(c.ValidFrom)
	}
	if c.ValidTo.Valid {
		vtStr = platform.FormatDate(c.ValidTo)
	}
	return PricingConditionDTO{
		ID:            c.ID.String(),
		Code:          c.Code,
		Name:          c.Name,
		ConditionType: c.ConditionType,
		CustomerID:    custStr,
		ItemID:        itemStr,
		MinQty:        platform.FormatNumeric(c.MinQty, 4),
		Value:         platform.FormatNumeric(c.Value, 4),
		Priority:      c.Priority,
		ValidFrom:     vfStr,
		ValidTo:       vtStr,
		IsActive:      c.IsActive,
		RowVersion:    c.RowVersion,
	}
}

func (r *SalesOrderRepository) CreatePricingCondition(ctx context.Context, scope []uuid.UUID, in CreatePricingConditionInput) (PricingConditionDTO, error) {
	var out PricingConditionDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).CreatePricingCondition(ctx, salesdb.CreatePricingConditionParams{
			OrganizationID: in.OrganizationID,
			Code:           in.Code,
			Name:           in.Name,
			ConditionType:  in.ConditionType,
			CustomerID:     in.CustomerID,
			ItemID:         in.ItemID,
			MinQty:         in.MinQty,
			Value:          in.Value,
			Priority:       in.Priority,
			ValidFrom:      in.ValidFrom,
			ValidTo:        in.ValidTo,
			IsActive:       in.IsActive,
			CreatedBy:      in.CreatedBy,
		})
		if e != nil {
			return httpx.MapDBError(e, "kode pricing condition sudah terdaftar")
		}
		out = toPricingConditionDTO(salesdb.SoPricingCondition{
			ID:            row.ID,
			OrganizationID: row.OrganizationID,
			Code:          row.Code,
			Name:          row.Name,
			ConditionType: row.ConditionType,
			CustomerID:    row.CustomerID,
			ItemID:        row.ItemID,
			MinQty:        row.MinQty,
			Value:         row.Value,
			Priority:      row.Priority,
			ValidFrom:     row.ValidFrom,
			ValidTo:       row.ValidTo,
			IsActive:      row.IsActive,
			RowVersion:    row.RowVersion,
		})
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListPricingConditions(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]PricingConditionDTO, int64, error) {
	var out []PricingConditionDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var e error
		total, e = qt.CountPricingConditions(ctx)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		rows, e := qt.ListPricingConditions(ctx, salesdb.ListPricingConditionsParams{Limit: limit, Offset: offset})
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = make([]PricingConditionDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, toPricingConditionDTO(salesdb.SoPricingCondition{
				ID:            row.ID,
				OrganizationID: row.OrganizationID,
				Code:          row.Code,
				Name:          row.Name,
				ConditionType: row.ConditionType,
				CustomerID:    row.CustomerID,
				ItemID:        row.ItemID,
				MinQty:        row.MinQty,
				Value:         row.Value,
				Priority:      row.Priority,
				ValidFrom:     row.ValidFrom,
				ValidTo:       row.ValidTo,
				IsActive:      row.IsActive,
				RowVersion:    row.RowVersion,
			}))
		}
		return nil
	})
	return out, total, err
}

func (r *SalesOrderRepository) DeletePricingCondition(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID) error {
	return r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		n, err := r.q.WithTx(tx).DeletePricingCondition(ctx, salesdb.DeletePricingConditionParams{
			ID:        id,
			UpdatedBy: &actor,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if n == 0 {
			return httpx.NotFound("pricing condition tidak ditemukan")
		}
		return nil
	})
}

func BuildPricePreview(customerID uuid.UUID, lines []PricePreviewLineInput, conds []salesdb.SoPricingCondition) PricePreviewResult {
	sortedConds := slices.Clone(conds)
	slices.SortFunc(sortedConds, func(a, b salesdb.SoPricingCondition) int {
		if a.Priority != b.Priority {
			if a.Priority < b.Priority {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Code, b.Code)
	})
	grossTot := new(big.Rat)
	discTot := new(big.Rat)
	taxTot := new(big.Rat)
	netTot := new(big.Rat)
	outLines := make([]PricePreviewLineResult, 0, len(lines))

	for _, l := range lines {
		res := EvaluateLinePricing(customerID, l.ItemID, l.OrderQty, l.UnitPrice, sortedConds)
		res.LineNo = l.LineNo
		if g, err := platform.ParseNumeric(res.GrossAmount); err == nil {
			grossTot.Add(grossTot, platform.NumericToRat(g))
		}
		if d, err := platform.ParseNumeric(res.DiscountAmount); err == nil {
			discTot.Add(discTot, platform.NumericToRat(d))
		}
		if txAmt, err := platform.ParseNumeric(res.TaxAmount); err == nil {
			taxTot.Add(taxTot, platform.NumericToRat(txAmt))
		}
		if n, err := platform.ParseNumeric(res.NetAmount); err == nil {
			netTot.Add(netTot, platform.NumericToRat(n))
		}
		outLines = append(outLines, res)
	}

	return PricePreviewResult{
		GrossTotal:    grossTot.FloatString(4),
		DiscountTotal: discTot.FloatString(4),
		TaxTotal:      taxTot.FloatString(4),
		NetTotal:      netTot.FloatString(4),
		Lines:         outLines,
	}
}

func (r *SalesOrderRepository) PreviewSalesOrderPricing(ctx context.Context, scope []uuid.UUID, customerID uuid.UUID, asOf pgtype.Date, lines []PricePreviewLineInput) (PricePreviewResult, error) {
	var out PricePreviewResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		rows, err := r.q.WithTx(tx).ListActivePricingConditionsForDate(ctx, asOf)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		conds := make([]salesdb.SoPricingCondition, 0, len(rows))
		for _, rRow := range rows {
			conds = append(conds, salesdb.SoPricingCondition{
				ID:            rRow.ID,
				OrganizationID: rRow.OrganizationID,
				Code:          rRow.Code,
				Name:          rRow.Name,
				ConditionType: rRow.ConditionType,
				CustomerID:    rRow.CustomerID,
				ItemID:        rRow.ItemID,
				MinQty:        rRow.MinQty,
				Value:         rRow.Value,
				Priority:      rRow.Priority,
				ValidFrom:     rRow.ValidFrom,
				ValidTo:       rRow.ValidTo,
				IsActive:      rRow.IsActive,
				RowVersion:    rRow.RowVersion,
			})
		}
		out = BuildPricePreview(customerID, lines, conds)
		return nil
	})
	return out, err
}

func evaluateCreditCheck(creditInfo salesdb.GetCustomerCreditInfoRow, openExposure, orderTotal pgtype.Numeric, overrideCredit bool) (string, error) {
	if creditInfo.IsCreditBlocked {
		if !overrideCredit {
			return "Blocked", httpx.Unprocessable("CREDIT_LIMIT_EXCEEDED", "pelanggan sedang dalam status Credit Hold")
		}
		return "Override", nil
	}
	limitRat := platform.NumericToRat(creditInfo.CreditLimit)
	if limitRat != nil && limitRat.Sign() > 0 {
		expRat := ratToZeroIfNeg(platform.NumericToRat(openExposure))
		ordRat := ratToZeroIfNeg(platform.NumericToRat(orderTotal))
		totalExposure := new(big.Rat).Add(expRat, ordRat)
		if totalExposure.Cmp(limitRat) > 0 {
			if !overrideCredit {
				return "Blocked", httpx.Unprocessable("CREDIT_LIMIT_EXCEEDED", "total komitmen melebihi batas kredit pelanggan ("+limitRat.FloatString(2)+")")
			}
			return "Override", nil
		}
	}
	return "Passed", nil
}

func checkCustomerCreditTx(ctx context.Context, qt *salesdb.Queries, orgID, customerID, orderID uuid.UUID, orderTotal pgtype.Numeric, overrideCredit bool) (string, error) {
	info, err := qt.GetCustomerCreditInfo(ctx, salesdb.GetCustomerCreditInfoParams{
		OrganizationID: orgID,
		PartyID:        customerID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "Passed", nil
		}
		return "", httpx.MapDBError(err, "")
	}
	openExp, err := qt.SumCustomerOpenSalesOrders(ctx, salesdb.SumCustomerOpenSalesOrdersParams{
		CustomerID: customerID,
		ID:         orderID,
	})
	if err != nil {
		return "", httpx.MapDBError(err, "")
	}
	return evaluateCreditCheck(info, openExp, orderTotal, overrideCredit)
}

func defaultZeroNumeric(n pgtype.Numeric) pgtype.Numeric {
	if n.Valid {
		return n
	}
	z, _ := platform.ParseNumeric("0.0000")
	return z
}

func computeDefaultNetAmount(l CreateSOLineInput) pgtype.Numeric {
	if l.NetAmount.Valid {
		return l.NetAmount
	}
	qRat := ratToZeroIfNeg(platform.NumericToRat(l.OrderQty))
	pRat := ratToZeroIfNeg(platform.NumericToRat(l.UnitPrice))
	res, err := platform.RatToNumeric(new(big.Rat).Mul(qRat, pRat), 4)
	if err != nil {
		return defaultZeroNumeric(pgtype.Numeric{})
	}
	return res
}

func ParseCreditLimitNum(raw string) pgtype.Numeric {
	v := strings.TrimSpace(raw)
	if v == "" {
		v = "0"
	}
	n, err := platform.ParseOptionalNumeric(v)
	if err != nil || !n.Valid {
		z, _ := platform.ParseNumeric("0.0000")
		return z
	}
	return n
}
