package httpapi

import (
	"context"
	"math/big"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/ardb"
	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *stubStore) ensureCreditMaps() {
	if s.creditAccounts == nil {
		s.creditAccounts = make(map[uuid.UUID]repository.CreditAccountDTO)
	}
	if s.blockedDocs == nil {
		s.blockedDocs = make(map[uuid.UUID]repository.CreditBlockedDocumentDTO)
	}
	if s.openAR == "" {
		s.openAR = "0"
	}
}

func (s *stubStore) CreateCreditAccountAndEmit(_ context.Context, _ []uuid.UUID, arg ardb.CreateCreditAccountParams, ev ardb.InsertOutboxParams) (repository.CreditAccountDTO, error) {
	s.ensureCreditMaps()
	for _, a := range s.creditAccounts {
		if a.CustomerID == arg.CustomerID.String() && a.CreditControlArea == arg.CreditControlArea {
			return repository.CreditAccountDTO{}, httpx.Conflict("DUPLICATE_RESOURCE", "credit account pelanggan sudah ada untuk area ini")
		}
	}
	id := uuid.New()
	dto := repository.CreditAccountDTO{
		ID: id.String(), CustomerID: arg.CustomerID.String(), CreditControlArea: arg.CreditControlArea,
		CreditLimit: platform.FormatNumeric(arg.CreditLimit, 4), CurrencyCode: arg.CurrencyCode,
		RiskCategory: arg.RiskCategory, Status: "Active", RowVersion: 1,
	}
	s.creditAccounts[id] = dto
	s.outbox = ev
	return dto, nil
}

func (s *stubStore) GetCreditAccount(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.CreditAccountDTO, error) {
	s.ensureCreditMaps()
	dto, ok := s.creditAccounts[id]
	if !ok {
		return repository.CreditAccountDTO{}, httpx.NotFound("credit account tidak ditemukan")
	}
	return dto, nil
}

func (s *stubStore) ListCreditAccountsWithCount(_ context.Context, _ []uuid.UUID, customerID *uuid.UUID, status *string, _, _ int32) ([]repository.CreditAccountDTO, int64, error) {
	s.ensureCreditMaps()
	out := make([]repository.CreditAccountDTO, 0)
	for _, a := range s.creditAccounts {
		if customerID != nil && a.CustomerID != customerID.String() {
			continue
		}
		if status != nil && a.Status != *status {
			continue
		}
		out = append(out, a)
	}
	return out, int64(len(out)), nil
}

func (s *stubStore) UpdateCreditAccountAndEmit(_ context.Context, _ []uuid.UUID, arg ardb.UpdateCreditAccountParams, ev ardb.InsertOutboxParams) (repository.CreditAccountDTO, error) {
	s.ensureCreditMaps()
	cur, ok := s.creditAccounts[arg.ID]
	if !ok || cur.RowVersion != arg.RowVersion {
		return repository.CreditAccountDTO{}, httpx.Conflict("VERSION_CONFLICT", "credit account tidak ditemukan atau rowVersion tidak cocok")
	}
	cur.CreditLimit = platform.FormatNumeric(arg.CreditLimit, 4)
	cur.RiskCategory = arg.RiskCategory
	cur.Status = arg.Status
	cur.RowVersion++
	s.creditAccounts[arg.ID] = cur
	s.outbox = ev
	return cur, nil
}

func (s *stubStore) GetCreditExposure(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.CreditExposureDTO, error) {
	s.ensureCreditMaps()
	acc, ok := s.creditAccounts[id]
	if !ok {
		return repository.CreditExposureDTO{}, httpx.NotFound("credit account tidak ditemukan")
	}
	limitRat, _ := new(big.Rat).SetString(acc.CreditLimit)
	openRat, _ := new(big.Rat).SetString(s.openAR)
	if limitRat == nil || openRat == nil {
		return repository.CreditExposureDTO{}, httpx.Internal("invalid credit values")
	}
	blockedRat := new(big.Rat)
	for _, d := range s.blockedDocs {
		if d.CustomerID == acc.CustomerID && d.Status == "Blocked" {
			r, _ := new(big.Rat).SetString(d.ExposureAmount)
			if r != nil {
				blockedRat.Add(blockedRat, r)
			}
		}
	}
	total := new(big.Rat).Add(openRat, blockedRat)
	available := new(big.Rat).Sub(limitRat, total)
	format := func(r *big.Rat) string {
		num, _ := platform.RatToNumeric(r, 4)
		return platform.FormatNumeric(num, 4)
	}
	return repository.CreditExposureDTO{
		AccountID: acc.ID, CustomerID: acc.CustomerID, CreditLimit: acc.CreditLimit,
		OpenAR: format(openRat), BlockedExposure: format(blockedRat),
		TotalExposure: format(total), AvailableCredit: format(available), CurrencyCode: acc.CurrencyCode,
	}, nil
}

func (s *stubStore) CreateCreditBlockedDocumentAndEmit(_ context.Context, _ []uuid.UUID, arg ardb.CreateCreditBlockedDocumentParams, ev ardb.InsertOutboxParams) (repository.CreditBlockedDocumentDTO, error) {
	s.ensureCreditMaps()
	id := uuid.New()
	dto := repository.CreditBlockedDocumentDTO{
		ID: id.String(), CreditControlArea: arg.CreditControlArea, CustomerID: arg.CustomerID.String(),
		SourceService: arg.SourceService, DocumentType: arg.DocumentType, DocumentID: arg.DocumentID.String(),
		DocumentNo: arg.DocumentNo, ExposureAmount: platform.FormatNumeric(arg.ExposureAmount, 4),
		CurrencyCode: arg.CurrencyCode, BlockReason: arg.BlockReason, Status: "Blocked", RowVersion: 1,
	}
	s.blockedDocs[id] = dto
	s.outbox = ev
	return dto, nil
}

func (s *stubStore) GetCreditBlockedDocument(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.CreditBlockedDocumentDTO, error) {
	s.ensureCreditMaps()
	dto, ok := s.blockedDocs[id]
	if !ok {
		return repository.CreditBlockedDocumentDTO{}, httpx.NotFound("blocked document tidak ditemukan")
	}
	return dto, nil
}

func (s *stubStore) ListCreditBlockedDocumentsWithCount(_ context.Context, _ []uuid.UUID, status *string, customerID *uuid.UUID, _, _ int32) ([]repository.CreditBlockedDocumentDTO, int64, error) {
	s.ensureCreditMaps()
	out := make([]repository.CreditBlockedDocumentDTO, 0)
	for _, d := range s.blockedDocs {
		if status != nil && d.Status != *status {
			continue
		}
		if customerID != nil && d.CustomerID != customerID.String() {
			continue
		}
		out = append(out, d)
	}
	return out, int64(len(out)), nil
}

func (s *stubStore) ReleaseCreditBlockedDocumentAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID, ev ardb.InsertOutboxParams) (repository.CreditBlockedDocumentDTO, error) {
	s.ensureCreditMaps()
	cur, ok := s.blockedDocs[id]
	if !ok || cur.RowVersion != rowVersion || cur.Status != "Blocked" {
		return repository.CreditBlockedDocumentDTO{}, httpx.Conflict("VERSION_CONFLICT", "blocked document tidak ditemukan / sudah dilepas / rowVersion tidak cocok")
	}
	cur.Status = "Released"
	actorStr := actor.String()
	cur.ReleasedBy = &actorStr
	now := time.Now().UTC().Format(time.RFC3339)
	cur.ReleasedAt = &now
	cur.RowVersion++
	s.blockedDocs[id] = cur
	s.outbox = ev
	return cur, nil
}
