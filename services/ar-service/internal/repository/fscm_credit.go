package repository

import (
	"context"
	"encoding/json"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/ardb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type CreditAccountDTO struct {
	ID                string `json:"id"`
	CustomerID        string `json:"customerId"`
	CreditControlArea string `json:"creditControlArea"`
	CreditLimit       string `json:"creditLimit"`
	CurrencyCode      string `json:"currencyCode"`
	RiskCategory      string `json:"riskCategory"`
	Status            string `json:"status"`
	RowVersion        int32  `json:"rowVersion"`
}

type CreditBlockedDocumentDTO struct {
	ID                string  `json:"id"`
	CreditControlArea string  `json:"creditControlArea"`
	CustomerID        string  `json:"customerId"`
	SourceService     string  `json:"sourceService"`
	DocumentType      string  `json:"documentType"`
	DocumentID        string  `json:"documentId"`
	DocumentNo        string  `json:"documentNo"`
	ExposureAmount    string  `json:"exposureAmount"`
	CurrencyCode      string  `json:"currencyCode"`
	BlockReason       string  `json:"blockReason"`
	Status            string  `json:"status"`
	ReleasedBy        *string `json:"releasedBy,omitempty"`
	ReleasedAt        *string `json:"releasedAt,omitempty"`
	RowVersion        int32   `json:"rowVersion"`
}

type CreditExposureDTO struct {
	AccountID       string `json:"accountId"`
	CustomerID      string `json:"customerId"`
	CreditLimit     string `json:"creditLimit"`
	OpenAR          string `json:"openAr"`
	BlockedExposure string `json:"blockedExposure"`
	TotalExposure   string `json:"totalExposure"`
	AvailableCredit string `json:"availableCredit"`
	CurrencyCode    string `json:"currencyCode"`
}

func creditAccountDTO(r ardb.GetCreditAccountRow) CreditAccountDTO {
	return CreditAccountDTO{
		ID: r.ID.String(), CustomerID: r.CustomerID.String(), CreditControlArea: r.CreditControlArea,
		CreditLimit: platform.FormatNumeric(r.CreditLimit, 4), CurrencyCode: r.CurrencyCode,
		RiskCategory: r.RiskCategory, Status: r.Status, RowVersion: r.RowVersion,
	}
}

func creditBlockedDocumentDTO(r ardb.GetCreditBlockedDocumentRow) CreditBlockedDocumentDTO {
	var releasedBy, releasedAt *string
	if r.ReleasedBy != nil {
		s := r.ReleasedBy.String()
		releasedBy = &s
	}
	if r.ReleasedAt.Valid {
		s := r.ReleasedAt.Time.UTC().Format(time.RFC3339)
		releasedAt = &s
	}
	return CreditBlockedDocumentDTO{
		ID: r.ID.String(), CreditControlArea: r.CreditControlArea, CustomerID: r.CustomerID.String(),
		SourceService: r.SourceService, DocumentType: r.DocumentType, DocumentID: r.DocumentID.String(),
		DocumentNo: r.DocumentNo, ExposureAmount: platform.FormatNumeric(r.ExposureAmount, 4),
		CurrencyCode: r.CurrencyCode, BlockReason: r.BlockReason, Status: r.Status,
		ReleasedBy: releasedBy, ReleasedAt: releasedAt, RowVersion: r.RowVersion,
	}
}

func (r *InvoiceRepository) CreateCreditAccountAndEmit(ctx context.Context, scope []uuid.UUID, arg ardb.CreateCreditAccountParams, ev ardb.InsertOutboxParams) (CreditAccountDTO, error) {
	var out CreditAccountDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateCreditAccount(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "credit account pelanggan sudah ada untuk area ini")
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetCreditAccount(ctx, created.ID)
		if e != nil {
			return e
		}
		out = creditAccountDTO(row)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) GetCreditAccount(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (CreditAccountDTO, error) {
	var out CreditAccountDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetCreditAccount(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = creditAccountDTO(row)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) ListCreditAccountsWithCount(ctx context.Context, scope []uuid.UUID, customerID *uuid.UUID, status *string, limit, offset int32) ([]CreditAccountDTO, int64, error) {
	var out []CreditAccountDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountCreditAccounts(ctx, ardb.CountCreditAccountsParams{CustomerID: customerID, Status: status})
		if e != nil {
			return e
		}
		rows, e := q.ListCreditAccounts(ctx, ardb.ListCreditAccountsParams{
			Limit: limit, Offset: offset, CustomerID: customerID, Status: status,
		})
		if e != nil {
			return e
		}
		out = make([]CreditAccountDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, creditAccountDTO(ardb.GetCreditAccountRow(row)))
		}
		return nil
	})
	return out, total, err
}

func (r *InvoiceRepository) UpdateCreditAccountAndEmit(ctx context.Context, scope []uuid.UUID, arg ardb.UpdateCreditAccountParams, ev ardb.InsertOutboxParams) (CreditAccountDTO, error) {
	var out CreditAccountDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.UpdateCreditAccount(ctx, arg); e != nil {
			return httpx.Conflict("VERSION_CONFLICT", "credit account tidak ditemukan atau rowVersion tidak cocok")
		}
		ev.AggregateID = arg.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetCreditAccount(ctx, arg.ID)
		if e != nil {
			return e
		}
		out = creditAccountDTO(row)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) GetCreditExposure(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (CreditExposureDTO, error) {
	var out CreditExposureDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		acc, e := q.GetCreditAccount(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		openARStr, e := q.GetCustomerOpenAR(ctx, acc.CustomerID)
		if e != nil {
			return e
		}
		blockedStr, e := q.GetCustomerBlockedExposure(ctx, acc.CustomerID)
		if e != nil {
			return e
		}
		openAR, e := platform.ParseNumeric(openARStr)
		if e != nil {
			return e
		}
		blocked, e := platform.ParseNumeric(blockedStr)
		if e != nil {
			return e
		}
		limitRat := platform.NumericToRat(acc.CreditLimit)
		openRat := platform.NumericToRat(openAR)
		blockedRat := platform.NumericToRat(blocked)
		if limitRat == nil || openRat == nil || blockedRat == nil {
			return httpx.BadRequest("nilai kredit tidak valid")
		}
		total := new(big.Rat).Add(openRat, blockedRat)
		available := new(big.Rat).Sub(limitRat, total)
		totalNum, e := platform.RatToNumeric(total, 4)
		if e != nil {
			return e
		}
		availNum, e := platform.RatToNumeric(available, 4)
		if e != nil {
			return e
		}
		out = CreditExposureDTO{
			AccountID: id.String(), CustomerID: acc.CustomerID.String(),
			CreditLimit:     platform.FormatNumeric(acc.CreditLimit, 4),
			OpenAR:          platform.FormatNumeric(openAR, 4),
			BlockedExposure: platform.FormatNumeric(blocked, 4),
			TotalExposure:   platform.FormatNumeric(totalNum, 4),
			AvailableCredit: platform.FormatNumeric(availNum, 4),
			CurrencyCode:    acc.CurrencyCode,
		}
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) CreateCreditBlockedDocumentAndEmit(ctx context.Context, scope []uuid.UUID, arg ardb.CreateCreditBlockedDocumentParams, ev ardb.InsertOutboxParams) (CreditBlockedDocumentDTO, error) {
	var out CreditBlockedDocumentDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateCreditBlockedDocument(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "dokumen sudah tercatat sebagai blocked document")
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetCreditBlockedDocument(ctx, created.ID)
		if e != nil {
			return e
		}
		out = creditBlockedDocumentDTO(row)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) GetCreditBlockedDocument(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (CreditBlockedDocumentDTO, error) {
	var out CreditBlockedDocumentDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetCreditBlockedDocument(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = creditBlockedDocumentDTO(row)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) ListCreditBlockedDocumentsWithCount(ctx context.Context, scope []uuid.UUID, status *string, customerID *uuid.UUID, limit, offset int32) ([]CreditBlockedDocumentDTO, int64, error) {
	var out []CreditBlockedDocumentDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountCreditBlockedDocuments(ctx, ardb.CountCreditBlockedDocumentsParams{Status: status, CustomerID: customerID})
		if e != nil {
			return e
		}
		rows, e := q.ListCreditBlockedDocuments(ctx, ardb.ListCreditBlockedDocumentsParams{
			Limit: limit, Offset: offset, Status: status, CustomerID: customerID,
		})
		if e != nil {
			return e
		}
		out = make([]CreditBlockedDocumentDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, creditBlockedDocumentDTO(ardb.GetCreditBlockedDocumentRow(row)))
		}
		return nil
	})
	return out, total, err
}

func (r *InvoiceRepository) ReleaseCreditBlockedDocumentAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID, ev ardb.InsertOutboxParams) (CreditBlockedDocumentDTO, error) {
	var out CreditBlockedDocumentDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.ReleaseCreditBlockedDocument(ctx, ardb.ReleaseCreditBlockedDocumentParams{
			ID: id, RowVersion: rowVersion, ReleasedBy: &actor,
		}); e != nil {
			return httpx.Conflict("VERSION_CONFLICT", "blocked document tidak ditemukan / sudah dilepas / rowVersion tidak cocok")
		}
		cur, e := q.GetCreditBlockedDocument(ctx, id)
		if e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{
			"id": id.String(), "customerId": cur.CustomerID.String(),
			"documentType": cur.DocumentType, "documentNo": cur.DocumentNo,
			"releasedBy": actor.String(),
		})
		ev.AggregateID = id
		ev.Payload = payload
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		row, e := q.GetCreditBlockedDocument(ctx, id)
		if e != nil {
			return e
		}
		out = creditBlockedDocumentDTO(row)
		return nil
	})
	return out, err
}
