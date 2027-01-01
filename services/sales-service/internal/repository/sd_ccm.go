package repository

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var (
	ErrConditionContractNotActive = errors.New("condition contract tidak aktif")
	ErrBillingPlanInvalid         = errors.New("billing plan tidak valid")
)

type ConditionContractDTO struct {
	ID                string  `json:"id"`
	ContractNo        string  `json:"contractNo"`
	Name              string  `json:"name"`
	CustomerID        string  `json:"customerId"`
	ConditionType     string  `json:"conditionType"`
	ItemID            *string `json:"itemId,omitempty"`
	RatePct           string  `json:"ratePct"`
	ValidFrom         string  `json:"validFrom"`
	ValidTo           *string `json:"validTo,omitempty"`
	SettlementBasis   string  `json:"settlementBasis"`
	SettledBaseAmount string  `json:"settledBaseAmount"`
	SettledAmount     string  `json:"settledAmount"`
	CurrencyCode      string  `json:"currencyCode"`
	Status            string  `json:"status"`
	SettledAt         *string `json:"settledAt,omitempty"`
	RowVersion        int32   `json:"rowVersion"`
}

type BillingPlanDTO struct {
	ID               string                  `json:"id"`
	PlanNo           string                  `json:"planNo"`
	SalesOrderID     string                  `json:"salesOrderId"`
	CustomerID       string                  `json:"customerId"`
	TotalAmount      string                  `json:"totalAmount"`
	InstallmentCount int32                   `json:"installmentCount"`
	Frequency        string                  `json:"frequency"`
	StartDate        string                  `json:"startDate"`
	EndDate          *string                 `json:"endDate,omitempty"`
	CurrencyCode     string                  `json:"currencyCode"`
	Status           string                  `json:"status"`
	Schedule         []BillingInstallmentDTO `json:"schedule"`
	RowVersion       int32                   `json:"rowVersion"`
}

type BillingInstallmentDTO struct {
	InstallmentNo int32  `json:"installmentNo"`
	DueDate       string `json:"dueDate"`
	Amount        string `json:"amount"`
}

type DropShipResult struct {
	ID               string  `json:"id"`
	OrderType        string  `json:"orderType"`
	ShipToCustomerID *string `json:"shipToCustomerId,omitempty"`
	VendorID         *string `json:"vendorId,omitempty"`
	RowVersion       int32   `json:"rowVersion"`
}

func numPtrStr(p *uuid.UUID) *string {
	if p == nil {
		return nil
	}
	s := p.String()
	return &s
}

func conditionContractDTO(r salesdb.GetConditionContractRow) ConditionContractDTO {
	var validTo *string
	if r.ValidTo.Valid {
		s := platform.FormatDate(r.ValidTo)
		validTo = &s
	}
	var settledAt *string
	if r.SettledAt.Valid {
		s := r.SettledAt.Time.UTC().Format(time.RFC3339)
		settledAt = &s
	}
	return ConditionContractDTO{
		ID: r.ID.String(), ContractNo: r.ContractNo, Name: r.Name,
		CustomerID: r.CustomerID.String(), ConditionType: r.ConditionType,
		ItemID: numPtrStr(r.ItemID), RatePct: platform.FormatNumeric(r.RatePct, 6),
		ValidFrom: platform.FormatDate(r.ValidFrom), ValidTo: validTo,
		SettlementBasis:   r.SettlementBasis,
		SettledBaseAmount: platform.FormatNumeric(r.SettledBaseAmount, 4),
		SettledAmount:     platform.FormatNumeric(r.SettledAmount, 4),
		CurrencyCode:      r.CurrencyCode, Status: r.Status, SettledAt: settledAt, RowVersion: r.RowVersion,
	}
}

func billingPlanDTO(r salesdb.GetBillingPlanRow, schedule []BillingInstallmentDTO) BillingPlanDTO {
	var endDate *string
	if r.EndDate.Valid {
		s := platform.FormatDate(r.EndDate)
		endDate = &s
	}
	return BillingPlanDTO{
		ID: r.ID.String(), PlanNo: r.PlanNo, SalesOrderID: r.SalesOrderID.String(),
		CustomerID: r.CustomerID.String(), TotalAmount: platform.FormatNumeric(r.TotalAmount, 4),
		InstallmentCount: r.InstallmentCount, Frequency: r.Frequency,
		StartDate: platform.FormatDate(r.StartDate), EndDate: endDate,
		CurrencyCode: r.CurrencyCode, Status: r.Status, Schedule: schedule, RowVersion: r.RowVersion,
	}
}

// CalculateRebate computes base * ratePct / 100 using exact *big.Rat arithmetic.
func CalculateRebate(base, ratePct pgtype.Numeric) (pgtype.Numeric, error) {
	b := platform.NumericToRat(base)
	r := platform.NumericToRat(ratePct)
	if b == nil || r == nil || b.Sign() < 0 || r.Sign() < 0 {
		return pgtype.Numeric{}, ErrBillingPlanInvalid
	}
	product := new(big.Rat).Mul(b, r)
	rebate := new(big.Rat).Quo(product, big.NewRat(100, 1))
	return platform.RatToNumeric(rebate, 4)
}

// BuildBillingSchedule splits total exactly across installments; the last
// installment carries the rounding remainder so the sum equals total.
func BuildBillingSchedule(total pgtype.Numeric, count int32, start pgtype.Date, frequency string) ([]BillingInstallmentDTO, error) {
	if count <= 0 || !start.Valid {
		return nil, ErrBillingPlanInvalid
	}
	var months int
	switch frequency {
	case "Monthly":
		months = 1
	case "Quarterly":
		months = 3
	case "SemiAnnual":
		months = 6
	case "Annual":
		months = 12
	default:
		return nil, ErrBillingPlanInvalid
	}
	totalRat := platform.NumericToRat(total)
	if totalRat == nil || totalRat.Sign() < 0 {
		return nil, ErrBillingPlanInvalid
	}
	// Scale to 4 decimals in integer space: totalScaled = total * 10000.
	scaledNum := new(big.Int).Mul(totalRat.Num(), big.NewInt(10000))
	perScaled := new(big.Int).Quo(scaledNum, new(big.Int).Mul(totalRat.Denom(), big.NewInt(int64(count))))
	out := make([]BillingInstallmentDTO, 0, count)
	assigned := new(big.Int)
	for i := int32(0); i < count; i++ {
		amt := new(big.Int)
		if i == count-1 {
			amt.Sub(scaledNum, assigned)
		} else {
			amt.Set(perScaled)
			assigned.Add(assigned, amt)
		}
		amtRat := new(big.Rat).SetFrac(amt, big.NewInt(10000))
		num, err := platform.RatToNumeric(amtRat, 4)
		if err != nil {
			return nil, err
		}
		due := start.Time.AddDate(0, months*int(i), 0)
		out = append(out, BillingInstallmentDTO{
			InstallmentNo: i + 1,
			DueDate:       due.Format("2006-01-02"),
			Amount:        platform.FormatNumeric(num, 4),
		})
	}
	return out, nil
}

func (r *SalesOrderRepository) CreateConditionContractAndEmit(ctx context.Context, scope []uuid.UUID, arg salesdb.CreateConditionContractParams, ev salesdb.InsertOutboxParams) (salesdb.GetConditionContractRow, error) {
	var out salesdb.GetConditionContractRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateConditionContract(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "contractNo sudah terdaftar")
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out, e = q.GetConditionContract(ctx, created.ID)
		return e
	})
	return out, err
}

func (r *SalesOrderRepository) GetConditionContract(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (ConditionContractDTO, error) {
	var out ConditionContractDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetConditionContract(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = conditionContractDTO(row)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListConditionContractsWithCount(ctx context.Context, scope []uuid.UUID, status *string, customerID *uuid.UUID, limit, offset int32) ([]ConditionContractDTO, int64, error) {
	var out []ConditionContractDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountConditionContracts(ctx, salesdb.CountConditionContractsParams{Status: status, CustomerID: customerID})
		if e != nil {
			return e
		}
		rows, e := q.ListConditionContracts(ctx, salesdb.ListConditionContractsParams{
			Limit: limit, Offset: offset, Status: status, CustomerID: customerID,
		})
		if e != nil {
			return e
		}
		out = make([]ConditionContractDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, conditionContractDTO(salesdb.GetConditionContractRow(row)))
		}
		return nil
	})
	return out, total, err
}

func (r *SalesOrderRepository) SettleConditionContractAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, baseAmount pgtype.Numeric, actor uuid.UUID, ev salesdb.InsertOutboxParams) (ConditionContractDTO, error) {
	var out ConditionContractDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetConditionContract(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		if cur.RowVersion != rowVersion {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion condition contract tidak cocok")
		}
		if cur.Status != "Active" {
			return ErrConditionContractNotActive
		}
		rebate, e := CalculateRebate(baseAmount, cur.RatePct)
		if e != nil {
			return httpx.BadRequest("baseAmount tidak valid")
		}
		settled, e := q.SettleConditionContract(ctx, salesdb.SettleConditionContractParams{
			SettledBaseAmount: baseAmount, SettledAmount: rebate, UpdatedBy: &actor,
			ID: id, RowVersion: rowVersion,
		})
		if e != nil {
			return httpx.MapDBError(e, "condition contract sudah diselesaikan")
		}
		payload, _ := json.Marshal(map[string]any{
			"id": id.String(), "contractNo": cur.ContractNo,
			"settledBaseAmount": platform.FormatNumeric(settled.SettledBaseAmount, 4),
			"settledAmount":     platform.FormatNumeric(settled.SettledAmount, 4),
			"conditionType":     cur.ConditionType, "currencyCode": cur.CurrencyCode,
		})
		ev.AggregateID = id
		ev.Payload = payload
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetConditionContract(ctx, id)
		if e != nil {
			return e
		}
		out = conditionContractDTO(row)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) UpdateSalesOrderDropShipAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, orderType string, shipTo, vendor *uuid.UUID, actor uuid.UUID, ev salesdb.InsertOutboxParams) (DropShipResult, error) {
	var out DropShipResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.UpdateSalesOrderDropShip(ctx, salesdb.UpdateSalesOrderDropShipParams{
			ID: id, OrderType: orderType, ShipToCustomerID: shipTo, VendorID: vendor,
			UpdatedBy: &actor, RowVersion: rowVersion,
		})
		if e != nil {
			return httpx.Conflict("VERSION_CONFLICT", "sales order tidak ditemukan / bukan Draft / rowVersion tidak cocok")
		}
		payload, _ := json.Marshal(map[string]any{
			"id": id.String(), "orderType": row.OrderType,
			"shipToCustomerId": numPtrStr(row.ShipToCustomerID), "vendorId": numPtrStr(row.VendorID),
		})
		ev.AggregateID = id
		ev.Payload = payload
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = DropShipResult{
			ID: id.String(), OrderType: row.OrderType,
			ShipToCustomerID: numPtrStr(row.ShipToCustomerID), VendorID: numPtrStr(row.VendorID),
			RowVersion: row.RowVersion,
		}
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) CreateBillingPlanAndEmit(ctx context.Context, scope []uuid.UUID, arg salesdb.CreateBillingPlanParams, ev salesdb.InsertOutboxParams) (BillingPlanDTO, error) {
	var out BillingPlanDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateBillingPlan(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "planNo sudah terdaftar")
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetBillingPlan(ctx, created.ID)
		if e != nil {
			return e
		}
		schedule, e := BuildBillingSchedule(row.TotalAmount, row.InstallmentCount, row.StartDate, row.Frequency)
		if e != nil {
			return e
		}
		out = billingPlanDTO(row, schedule)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) GetBillingPlan(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (BillingPlanDTO, error) {
	var out BillingPlanDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetBillingPlan(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		schedule, e := BuildBillingSchedule(row.TotalAmount, row.InstallmentCount, row.StartDate, row.Frequency)
		if e != nil {
			return e
		}
		out = billingPlanDTO(row, schedule)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListBillingPlansWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]BillingPlanDTO, int64, error) {
	var out []BillingPlanDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountBillingPlans(ctx, status)
		if e != nil {
			return e
		}
		rows, e := q.ListBillingPlans(ctx, salesdb.ListBillingPlansParams{Limit: limit, Offset: offset, Status: status})
		if e != nil {
			return e
		}
		out = make([]BillingPlanDTO, 0, len(rows))
		for _, row := range rows {
			g := salesdb.GetBillingPlanRow(row)
			schedule, e := BuildBillingSchedule(g.TotalAmount, g.InstallmentCount, g.StartDate, g.Frequency)
			if e != nil {
				return e
			}
			out = append(out, billingPlanDTO(g, schedule))
		}
		return nil
	})
	return out, total, err
}

func (r *SalesOrderRepository) CancelBillingPlanAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID, ev salesdb.InsertOutboxParams) (BillingPlanDTO, error) {
	var out BillingPlanDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.CancelBillingPlan(ctx, salesdb.CancelBillingPlanParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor,
		}); e != nil {
			return httpx.Conflict("VERSION_CONFLICT", "billing plan tidak ditemukan / tidak aktif / rowVersion tidak cocok")
		}
		ev.AggregateID = id
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetBillingPlan(ctx, id)
		if e != nil {
			return e
		}
		schedule, e := BuildBillingSchedule(row.TotalAmount, row.InstallmentCount, row.StartDate, row.Frequency)
		if e != nil {
			return e
		}
		out = billingPlanDTO(row, schedule)
		return nil
	})
	return out, err
}
