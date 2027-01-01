package httpapi

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (m *memSalesStore) contractDTO(r salesdb.GetConditionContractRow) repository.ConditionContractDTO {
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
	var itemID *string
	if r.ItemID != nil {
		s := r.ItemID.String()
		itemID = &s
	}
	return repository.ConditionContractDTO{
		ID: r.ID.String(), ContractNo: r.ContractNo, Name: r.Name,
		CustomerID: r.CustomerID.String(), ConditionType: r.ConditionType, ItemID: itemID,
		RatePct: platform.FormatNumeric(r.RatePct, 6), ValidFrom: platform.FormatDate(r.ValidFrom),
		ValidTo: validTo, SettlementBasis: r.SettlementBasis,
		SettledBaseAmount: platform.FormatNumeric(r.SettledBaseAmount, 4),
		SettledAmount:     platform.FormatNumeric(r.SettledAmount, 4),
		CurrencyCode:      r.CurrencyCode, Status: r.Status, SettledAt: settledAt, RowVersion: r.RowVersion,
	}
}

func (m *memSalesStore) CreateConditionContractAndEmit(_ context.Context, _ []uuid.UUID, arg salesdb.CreateConditionContractParams, ev salesdb.InsertOutboxParams) (salesdb.GetConditionContractRow, error) {
	for _, r := range m.contracts {
		if r.ContractNo == arg.ContractNo {
			return salesdb.GetConditionContractRow{}, httpx.Conflict("DUPLICATE_RESOURCE", "contractNo sudah terdaftar")
		}
	}
	zero, _ := platform.ParseNumeric("0")
	id := uuid.New()
	row := salesdb.GetConditionContractRow{
		ID: id, OrganizationID: arg.OrganizationID, ContractNo: arg.ContractNo, Name: arg.Name,
		CustomerID: arg.CustomerID, ConditionType: arg.ConditionType, ItemID: arg.ItemID,
		RatePct: arg.RatePct, ValidFrom: arg.ValidFrom, ValidTo: arg.ValidTo,
		SettlementBasis: arg.SettlementBasis, SettledBaseAmount: zero, SettledAmount: zero,
		CurrencyCode: arg.CurrencyCode, Status: "Active", RowVersion: 1,
	}
	m.contracts[id] = row
	return row, nil
}

func (m *memSalesStore) GetConditionContract(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.ConditionContractDTO, error) {
	r, ok := m.contracts[id]
	if !ok {
		return repository.ConditionContractDTO{}, httpx.NotFound("condition contract tidak ditemukan")
	}
	return m.contractDTO(r), nil
}

func (m *memSalesStore) ListConditionContractsWithCount(_ context.Context, _ []uuid.UUID, status *string, customerID *uuid.UUID, _, _ int32) ([]repository.ConditionContractDTO, int64, error) {
	out := make([]repository.ConditionContractDTO, 0)
	for _, r := range m.contracts {
		if status != nil && r.Status != *status {
			continue
		}
		if customerID != nil && r.CustomerID != *customerID {
			continue
		}
		out = append(out, m.contractDTO(r))
	}
	return out, int64(len(out)), nil
}

func (m *memSalesStore) SettleConditionContractAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, baseAmount pgtype.Numeric, _ uuid.UUID, _ salesdb.InsertOutboxParams) (repository.ConditionContractDTO, error) {
	r, ok := m.contracts[id]
	if !ok {
		return repository.ConditionContractDTO{}, httpx.NotFound("condition contract tidak ditemukan")
	}
	if r.RowVersion != rowVersion {
		return repository.ConditionContractDTO{}, httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
	}
	if r.Status != "Active" {
		return repository.ConditionContractDTO{}, repository.ErrConditionContractNotActive
	}
	rebate, err := repository.CalculateRebate(baseAmount, r.RatePct)
	if err != nil {
		return repository.ConditionContractDTO{}, httpx.BadRequest("baseAmount tidak valid")
	}
	r.SettledBaseAmount = baseAmount
	r.SettledAmount = rebate
	r.Status = "Settled"
	r.SettledAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	r.RowVersion++
	m.contracts[id] = r
	return m.contractDTO(r), nil
}

func (m *memSalesStore) UpdateSalesOrderDropShipAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, orderType string, shipTo, vendor *uuid.UUID, _ uuid.UUID, _ salesdb.InsertOutboxParams) (repository.DropShipResult, error) {
	d, ok := m.orders[id]
	if !ok || d.Header.Status != "Draft" || d.Header.RowVersion != rowVersion {
		return repository.DropShipResult{}, httpx.Conflict("VERSION_CONFLICT", "sales order tidak ditemukan / bukan Draft / rowVersion tidak cocok")
	}
	d.Header.RowVersion++
	m.orders[id] = d
	res := repository.DropShipResult{
		ID: id.String(), OrderType: orderType, RowVersion: d.Header.RowVersion,
	}
	if shipTo != nil {
		s := shipTo.String()
		res.ShipToCustomerID = &s
	}
	if vendor != nil {
		s := vendor.String()
		res.VendorID = &s
	}
	m.dropShips[id] = res
	return res, nil
}

func (m *memSalesStore) CreateBillingPlanAndEmit(_ context.Context, _ []uuid.UUID, arg salesdb.CreateBillingPlanParams, _ salesdb.InsertOutboxParams) (repository.BillingPlanDTO, error) {
	for _, p := range m.billingPlans {
		if p.PlanNo == arg.PlanNo {
			return repository.BillingPlanDTO{}, httpx.Conflict("DUPLICATE_RESOURCE", "planNo sudah terdaftar")
		}
	}
	id := uuid.New()
	row := salesdb.GetBillingPlanRow{
		ID: id, OrganizationID: arg.OrganizationID, PlanNo: arg.PlanNo,
		SalesOrderID: arg.SalesOrderID, CustomerID: arg.CustomerID, TotalAmount: arg.TotalAmount,
		InstallmentCount: arg.InstallmentCount, Frequency: arg.Frequency,
		StartDate: arg.StartDate, EndDate: arg.EndDate, CurrencyCode: arg.CurrencyCode,
		Status: "Active", RowVersion: 1,
	}
	m.billingPlans[id] = row
	return m.billingPlanDTO(row)
}

func (m *memSalesStore) billingPlanDTO(r salesdb.GetBillingPlanRow) (repository.BillingPlanDTO, error) {
	schedule, err := repository.BuildBillingSchedule(r.TotalAmount, r.InstallmentCount, r.StartDate, r.Frequency)
	if err != nil {
		return repository.BillingPlanDTO{}, err
	}
	var endDate *string
	if r.EndDate.Valid {
		s := platform.FormatDate(r.EndDate)
		endDate = &s
	}
	return repository.BillingPlanDTO{
		ID: r.ID.String(), PlanNo: r.PlanNo, SalesOrderID: r.SalesOrderID.String(),
		CustomerID: r.CustomerID.String(), TotalAmount: platform.FormatNumeric(r.TotalAmount, 4),
		InstallmentCount: r.InstallmentCount, Frequency: r.Frequency,
		StartDate: platform.FormatDate(r.StartDate), EndDate: endDate,
		CurrencyCode: r.CurrencyCode, Status: r.Status, Schedule: schedule, RowVersion: r.RowVersion,
	}, nil
}

func (m *memSalesStore) GetBillingPlan(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.BillingPlanDTO, error) {
	r, ok := m.billingPlans[id]
	if !ok {
		return repository.BillingPlanDTO{}, httpx.NotFound("billing plan tidak ditemukan")
	}
	return m.billingPlanDTO(r)
}

func (m *memSalesStore) ListBillingPlansWithCount(_ context.Context, _ []uuid.UUID, status *string, _, _ int32) ([]repository.BillingPlanDTO, int64, error) {
	out := make([]repository.BillingPlanDTO, 0)
	for _, r := range m.billingPlans {
		if status != nil && r.Status != *status {
			continue
		}
		dto, err := m.billingPlanDTO(r)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, dto)
	}
	return out, int64(len(out)), nil
}

func (m *memSalesStore) CancelBillingPlanAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, _ uuid.UUID, _ salesdb.InsertOutboxParams) (repository.BillingPlanDTO, error) {
	r, ok := m.billingPlans[id]
	if !ok || r.Status != "Active" || r.RowVersion != rowVersion {
		return repository.BillingPlanDTO{}, httpx.Conflict("VERSION_CONFLICT", "billing plan tidak ditemukan / tidak aktif / rowVersion tidak cocok")
	}
	r.Status = "Cancelled"
	r.RowVersion++
	m.billingPlans[id] = r
	return m.billingPlanDTO(r)
}
