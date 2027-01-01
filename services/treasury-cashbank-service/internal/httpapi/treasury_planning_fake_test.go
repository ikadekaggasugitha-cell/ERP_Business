package httpapi

import (
	"context"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

func (f *fakeTreasuryStore) CreateCashForecastLineAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.CreateCashForecastLineParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateCashForecastLineRow, error) {
	id := uuid.New()
	f.forecastLines = append(f.forecastLines, treasurydb.ListCashForecastLinesRow{
		ID: id, OrganizationID: arg.OrganizationID, SourceType: arg.SourceType, SourceRef: arg.SourceRef,
		Direction: arg.Direction, Amount: arg.Amount, CurrencyCode: arg.CurrencyCode,
		ExpectedDate: arg.ExpectedDate, Status: arg.Status, Description: arg.Description, RowVersion: 1,
	})
	f.planningEvents = append(f.planningEvents, ev)
	return treasurydb.CreateCashForecastLineRow{
		ID: id, SourceType: arg.SourceType, SourceRef: arg.SourceRef, Direction: arg.Direction,
		Amount: arg.Amount, CurrencyCode: arg.CurrencyCode, ExpectedDate: arg.ExpectedDate,
		Status: arg.Status, Description: arg.Description, RowVersion: 1,
	}, nil
}

func (f *fakeTreasuryStore) GetCashForecastLine(_ context.Context, _ []uuid.UUID, id uuid.UUID) (treasurydb.GetCashForecastLineRow, error) {
	for _, l := range f.forecastLines {
		if l.ID == id {
			return treasurydb.GetCashForecastLineRow{
				ID: l.ID, OrganizationID: l.OrganizationID, SourceType: l.SourceType, SourceRef: l.SourceRef,
				Direction: l.Direction, Amount: l.Amount, CurrencyCode: l.CurrencyCode,
				ExpectedDate: l.ExpectedDate, Status: l.Status, Description: l.Description, RowVersion: l.RowVersion,
			}, nil
		}
	}
	return treasurydb.GetCashForecastLineRow{}, httpx.NotFound("cash forecast line tidak ditemukan")
}

func (f *fakeTreasuryStore) ListCashForecastLinesWithCount(_ context.Context, _ []uuid.UUID, arg treasurydb.ListCashForecastLinesParams) ([]treasurydb.ListCashForecastLinesRow, int64, error) {
	out := make([]treasurydb.ListCashForecastLinesRow, 0)
	for _, l := range f.forecastLines {
		if arg.SourceType != nil && l.SourceType != *arg.SourceType {
			continue
		}
		if arg.Status != nil && l.Status != *arg.Status {
			continue
		}
		if arg.Direction != nil && l.Direction != *arg.Direction {
			continue
		}
		out = append(out, l)
	}
	return out, int64(len(out)), nil
}

func (f *fakeTreasuryStore) ListOpenCashForecastLines(_ context.Context, _ []uuid.UUID) ([]treasurydb.ListOpenCashForecastLinesRow, error) {
	return f.openLines, nil
}

func (f *fakeTreasuryStore) UpdateCashForecastLineAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.UpdateCashForecastLineParams, ev treasurydb.InsertOutboxParams) (int32, error) {
	for i := range f.forecastLines {
		if f.forecastLines[i].ID == arg.ID && f.forecastLines[i].RowVersion == arg.RowVersion {
			f.forecastLines[i].Direction = arg.Direction
			f.forecastLines[i].Amount = arg.Amount
			f.forecastLines[i].CurrencyCode = arg.CurrencyCode
			f.forecastLines[i].ExpectedDate = arg.ExpectedDate
			f.forecastLines[i].Status = arg.Status
			f.forecastLines[i].Description = arg.Description
			f.forecastLines[i].RowVersion++
			f.planningEvents = append(f.planningEvents, ev)
			return f.forecastLines[i].RowVersion, nil
		}
	}
	return 0, httpx.Conflict("VERSION_CONFLICT", "cash forecast line tidak ditemukan atau rowVersion tidak cocok")
}

func (f *fakeTreasuryStore) SoftDeleteCashForecastLineAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.SoftDeleteCashForecastLineParams, ev treasurydb.InsertOutboxParams) (int64, error) {
	for i := range f.forecastLines {
		if f.forecastLines[i].ID == arg.ID && f.forecastLines[i].RowVersion == arg.RowVersion {
			f.forecastLines = append(f.forecastLines[:i], f.forecastLines[i+1:]...)
			f.planningEvents = append(f.planningEvents, ev)
			return 1, nil
		}
	}
	return 0, nil
}

func (f *fakeTreasuryStore) CreateLoanContractAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.CreateLoanContractParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateLoanContractRow, error) {
	id := uuid.New()
	f.loanContracts = append(f.loanContracts, treasurydb.ListLoanContractsRow{
		ID: id, OrganizationID: arg.OrganizationID, LoanNo: arg.LoanNo, LenderName: arg.LenderName,
		PrincipalAmount: arg.PrincipalAmount, CurrencyCode: arg.CurrencyCode, InterestRate: arg.InterestRate,
		TermMonths: arg.TermMonths, StartDate: arg.StartDate, MaturityDate: arg.MaturityDate,
		PaymentFrequency: arg.PaymentFrequency, Status: arg.Status, Notes: arg.Notes, RowVersion: 1,
	})
	f.planningEvents = append(f.planningEvents, ev)
	return treasurydb.CreateLoanContractRow{
		ID: id, LoanNo: arg.LoanNo, LenderName: arg.LenderName, PrincipalAmount: arg.PrincipalAmount,
		CurrencyCode: arg.CurrencyCode, InterestRate: arg.InterestRate, TermMonths: arg.TermMonths,
		StartDate: arg.StartDate, MaturityDate: arg.MaturityDate, PaymentFrequency: arg.PaymentFrequency,
		Status: arg.Status, Notes: arg.Notes, RowVersion: 1,
	}, nil
}

func (f *fakeTreasuryStore) GetLoanContract(_ context.Context, _ []uuid.UUID, id uuid.UUID) (treasurydb.GetLoanContractRow, error) {
	for _, l := range f.loanContracts {
		if l.ID == id {
			return treasurydb.GetLoanContractRow{
				ID: l.ID, OrganizationID: l.OrganizationID, LoanNo: l.LoanNo, LenderName: l.LenderName,
				PrincipalAmount: l.PrincipalAmount, CurrencyCode: l.CurrencyCode, InterestRate: l.InterestRate,
				TermMonths: l.TermMonths, StartDate: l.StartDate, MaturityDate: l.MaturityDate,
				PaymentFrequency: l.PaymentFrequency, Status: l.Status, Notes: l.Notes, RowVersion: l.RowVersion,
			}, nil
		}
	}
	return treasurydb.GetLoanContractRow{}, httpx.NotFound("kontrak pinjaman tidak ditemukan")
}

func (f *fakeTreasuryStore) ListLoanContractsWithCount(_ context.Context, _ []uuid.UUID, arg treasurydb.ListLoanContractsParams) ([]treasurydb.ListLoanContractsRow, int64, error) {
	out := make([]treasurydb.ListLoanContractsRow, 0)
	for _, l := range f.loanContracts {
		if arg.Status != nil && l.Status != *arg.Status {
			continue
		}
		out = append(out, l)
	}
	return out, int64(len(out)), nil
}

func (f *fakeTreasuryStore) UpdateLoanContractAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.UpdateLoanContractParams, ev treasurydb.InsertOutboxParams) (int32, error) {
	for i := range f.loanContracts {
		if f.loanContracts[i].ID == arg.ID && f.loanContracts[i].RowVersion == arg.RowVersion {
			f.loanContracts[i].LenderName = arg.LenderName
			f.loanContracts[i].PrincipalAmount = arg.PrincipalAmount
			f.loanContracts[i].CurrencyCode = arg.CurrencyCode
			f.loanContracts[i].InterestRate = arg.InterestRate
			f.loanContracts[i].TermMonths = arg.TermMonths
			f.loanContracts[i].StartDate = arg.StartDate
			f.loanContracts[i].MaturityDate = arg.MaturityDate
			f.loanContracts[i].PaymentFrequency = arg.PaymentFrequency
			f.loanContracts[i].Status = arg.Status
			f.loanContracts[i].Notes = arg.Notes
			f.loanContracts[i].RowVersion++
			f.planningEvents = append(f.planningEvents, ev)
			return f.loanContracts[i].RowVersion, nil
		}
	}
	return 0, httpx.Conflict("VERSION_CONFLICT", "kontrak pinjaman tidak ditemukan atau rowVersion tidak cocok")
}

func (f *fakeTreasuryStore) SoftDeleteLoanContractAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.SoftDeleteLoanContractParams, ev treasurydb.InsertOutboxParams) (int64, error) {
	for i := range f.loanContracts {
		if f.loanContracts[i].ID == arg.ID && f.loanContracts[i].RowVersion == arg.RowVersion {
			f.loanContracts = append(f.loanContracts[:i], f.loanContracts[i+1:]...)
			f.planningEvents = append(f.planningEvents, ev)
			return 1, nil
		}
	}
	return 0, nil
}

func (f *fakeTreasuryStore) CreateFxHedgeContractAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.CreateFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateFxHedgeContractRow, error) {
	id := uuid.New()
	f.fxHedges = append(f.fxHedges, treasurydb.ListFxHedgeContractsRow{
		ID: id, OrganizationID: arg.OrganizationID, HedgeNo: arg.HedgeNo, HedgeType: arg.HedgeType,
		CurrencyPair: arg.CurrencyPair, NotionalAmount: arg.NotionalAmount, ContractedRate: arg.ContractedRate,
		SettlementDate: arg.SettlementDate, Counterparty: arg.Counterparty, Status: arg.Status,
		Notes: arg.Notes, RowVersion: 1,
	})
	f.planningEvents = append(f.planningEvents, ev)
	return treasurydb.CreateFxHedgeContractRow{
		ID: id, HedgeNo: arg.HedgeNo, HedgeType: arg.HedgeType, CurrencyPair: arg.CurrencyPair,
		NotionalAmount: arg.NotionalAmount, ContractedRate: arg.ContractedRate,
		SettlementDate: arg.SettlementDate, Counterparty: arg.Counterparty, Status: arg.Status,
		Notes: arg.Notes, RowVersion: 1,
	}, nil
}

func (f *fakeTreasuryStore) GetFxHedgeContract(_ context.Context, _ []uuid.UUID, id uuid.UUID) (treasurydb.GetFxHedgeContractRow, error) {
	for _, h := range f.fxHedges {
		if h.ID == id {
			return treasurydb.GetFxHedgeContractRow{
				ID: h.ID, OrganizationID: h.OrganizationID, HedgeNo: h.HedgeNo, HedgeType: h.HedgeType,
				CurrencyPair: h.CurrencyPair, NotionalAmount: h.NotionalAmount, ContractedRate: h.ContractedRate,
				SettlementDate: h.SettlementDate, Counterparty: h.Counterparty, Status: h.Status,
				Notes: h.Notes, RowVersion: h.RowVersion,
			}, nil
		}
	}
	return treasurydb.GetFxHedgeContractRow{}, httpx.NotFound("kontrak FX hedge tidak ditemukan")
}

func (f *fakeTreasuryStore) ListFxHedgeContractsWithCount(_ context.Context, _ []uuid.UUID, arg treasurydb.ListFxHedgeContractsParams) ([]treasurydb.ListFxHedgeContractsRow, int64, error) {
	out := make([]treasurydb.ListFxHedgeContractsRow, 0)
	for _, h := range f.fxHedges {
		if arg.Status != nil && h.Status != *arg.Status {
			continue
		}
		out = append(out, h)
	}
	return out, int64(len(out)), nil
}

func (f *fakeTreasuryStore) UpdateFxHedgeContractAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.UpdateFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (int32, error) {
	for i := range f.fxHedges {
		if f.fxHedges[i].ID == arg.ID && f.fxHedges[i].RowVersion == arg.RowVersion {
			f.fxHedges[i].HedgeType = arg.HedgeType
			f.fxHedges[i].CurrencyPair = arg.CurrencyPair
			f.fxHedges[i].NotionalAmount = arg.NotionalAmount
			f.fxHedges[i].ContractedRate = arg.ContractedRate
			f.fxHedges[i].SettlementDate = arg.SettlementDate
			f.fxHedges[i].Counterparty = arg.Counterparty
			f.fxHedges[i].Status = arg.Status
			f.fxHedges[i].Notes = arg.Notes
			f.fxHedges[i].RowVersion++
			f.planningEvents = append(f.planningEvents, ev)
			return f.fxHedges[i].RowVersion, nil
		}
	}
	return 0, httpx.Conflict("VERSION_CONFLICT", "kontrak FX hedge tidak ditemukan atau rowVersion tidak cocok")
}

func (f *fakeTreasuryStore) SoftDeleteFxHedgeContractAndEmit(_ context.Context, _ []uuid.UUID, arg treasurydb.SoftDeleteFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (int64, error) {
	for i := range f.fxHedges {
		if f.fxHedges[i].ID == arg.ID && f.fxHedges[i].RowVersion == arg.RowVersion {
			f.fxHedges = append(f.fxHedges[:i], f.fxHedges[i+1:]...)
			f.planningEvents = append(f.planningEvents, ev)
			return 1, nil
		}
	}
	return 0, nil
}
