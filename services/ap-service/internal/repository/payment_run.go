package repository

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/apdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type PaymentRunItemDTO struct {
	ID           string `json:"id"`
	PaymentRunID string `json:"paymentRunId"`
	ApInvoiceID  string `json:"apInvoiceId"`
	InvoiceDate  string `json:"invoiceDate"`
	InvoiceNo    string `json:"invoiceNo"`
	VendorID     string `json:"vendorId"`
	DueDate      string `json:"dueDate"`
	PayAmount    string `json:"payAmount"`
	Selected     bool   `json:"selected"`
	RowVersion   int32  `json:"rowVersion"`
}

type PaymentRunDTO struct {
	ID            string              `json:"id"`
	RunNo         string              `json:"runNo"`
	RunDate       string              `json:"runDate"`
	DueDateCutoff string              `json:"dueDateCutoff"`
	BankAccountID string              `json:"bankAccountId,omitempty"`
	CurrencyCode  string              `json:"currencyCode"`
	Status        string              `json:"status"`
	TotalAmount   string              `json:"totalAmount"`
	InvoiceCount  int32               `json:"invoiceCount"`
	CreatedBy     string              `json:"createdBy,omitempty"`
	RowVersion    int32               `json:"rowVersion"`
	Items         []PaymentRunItemDTO `json:"items,omitempty"`
}

func (r *InvoiceRepository) CreatePaymentRunProposal(
	ctx context.Context, scope []uuid.UUID,
	orgID, actor uuid.UUID, runNo string, runDate, dueCutoff pgtype.Date,
	bankAccountID *uuid.UUID, currencyCode string,
) (PaymentRunDTO, error) {
	var out PaymentRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var currFilter *string
		if currencyCode != "" {
			currFilter = &currencyCode
		} else {
			currencyCode = "IDR"
		}
		eligible, err := qt.ListPayableInvoicesForRun(ctx, apdb.ListPayableInvoicesForRunParams{
			DueCutoff:    dueCutoff,
			CurrencyCode: currFilter,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}

		totRat := new(big.Rat)
		for _, inv := range eligible {
			if amtRat := platform.NumericToRat(inv.OutstandingAmount); amtRat != nil {
				totRat.Add(totRat, amtRat)
			}
		}
		totNum, err := platform.RatToNumeric(totRat, 4)
		if err != nil {
			return httpx.BadRequest("gagal menghitung total payment run")
		}

		runRow, err := qt.CreatePaymentRun(ctx, apdb.CreatePaymentRunParams{
			OrganizationID: orgID,
			RunNo:          runNo,
			RunDate:        runDate,
			DueDateCutoff:  dueCutoff,
			BankAccountID:  bankAccountID,
			CurrencyCode:   currencyCode,
			TotalAmount:    totNum,
			InvoiceCount:   int32(len(eligible)),
			CreatedBy:      actor,
		})
		if err != nil {
			return httpx.MapDBError(err, "runNo payment run sudah digunakan")
		}

		items := make([]PaymentRunItemDTO, 0, len(eligible))
		for _, inv := range eligible {
			itRow, err := qt.CreatePaymentRunItem(ctx, apdb.CreatePaymentRunItemParams{
				OrganizationID: orgID,
				PaymentRunID:   runRow.ID,
				ApInvoiceID:    inv.ID,
				InvoiceDate:    inv.InvoiceDate,
				InvoiceNo:      inv.InvoiceNo,
				VendorID:       inv.VendorID,
				DueDate:        inv.DueDate,
				PayAmount:      inv.OutstandingAmount,
				Selected:       true,
				CreatedBy:      actor,
			})
			if err != nil {
				return httpx.MapDBError(err, "")
			}
			items = append(items, toPaymentRunItemDTO(itRow))
		}
		out = toPaymentRunDTO(runRow, items)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) ListPaymentRuns(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]PaymentRunDTO, int64, error) {
	var out []PaymentRunDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountPaymentRuns(ctx)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		rows, err := qt.ListPaymentRuns(ctx, apdb.ListPaymentRunsParams{Limit: limit, Offset: offset})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = make([]PaymentRunDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, toPaymentRunDTO(apdb.CreatePaymentRunRow(row), nil))
		}
		return nil
	})
	return out, total, err
}

func (r *InvoiceRepository) GetPaymentRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (PaymentRunDTO, error) {
	var out PaymentRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		row, err := qt.GetPaymentRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payment run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		itemRows, err := qt.ListPaymentRunItems(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		items := make([]PaymentRunItemDTO, 0, len(itemRows))
		for _, it := range itemRows {
			items = append(items, toPaymentRunItemDTO(apdb.CreatePaymentRunItemRow(it)))
		}
		out = toPaymentRunDTO(apdb.CreatePaymentRunRow(row), items)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) TogglePaymentRunItem(ctx context.Context, scope []uuid.UUID, runID, itemID uuid.UUID, selected bool, actor uuid.UUID) (PaymentRunDTO, error) {
	var out PaymentRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, err := qt.GetPaymentRun(ctx, runID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payment run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if cur.Status != "Proposal" {
			return httpx.Conflict("INVALID_STATE", "hanya payment run berstatus Proposal yang dapat diubah")
		}
		if _, err := qt.TogglePaymentRunItem(ctx, apdb.TogglePaymentRunItemParams{
			PaymentRunID: runID,
			ID:           itemID,
			Selected:     selected,
			UpdatedBy:    &actor,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("item payment run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if _, err := qt.RecalcPaymentRunTotals(ctx, apdb.RecalcPaymentRunTotalsParams{
			ID:        runID,
			UpdatedBy: &actor,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	return r.GetPaymentRun(ctx, scope, runID)
}

func (r *InvoiceRepository) ApprovePaymentRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, actor uuid.UUID) (PaymentRunDTO, error) {
	var out PaymentRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		row, err := qt.GetPaymentRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payment run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if row.Status != "Proposal" {
			return httpx.Conflict("INVALID_STATE", "hanya payment run Proposal yang dapat disetujui")
		}
		if row.InvoiceCount <= 0 {
			return httpx.Unprocessable("EMPTY_PROPOSAL", "pilih minimal 1 tagihan vendor sebelum menyetujui")
		}
		newVer, err := qt.ApprovePaymentRun(ctx, apdb.ApprovePaymentRunParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &actor,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "payment run berubah secara bersamaan")
			}
			return httpx.MapDBError(err, "")
		}
		row.Status = "Approved"
		row.RowVersion = newVer
		out = toPaymentRunDTO(apdb.CreatePaymentRunRow(row), nil)
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) ExecutePaymentRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, actor, corrID uuid.UUID) (PaymentRunDTO, error) {
	var out PaymentRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		row, err := qt.GetPaymentRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payment run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if row.Status != "Approved" {
			return httpx.Conflict("INVALID_STATE", "hanya payment run Approved yang dapat dieksekusi")
		}
		items, err := qt.ListPaymentRunItems(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		for _, it := range items {
			if !it.Selected {
				continue
			}
			if _, err := qt.SettleAPInvoiceByPaymentRun(ctx, apdb.SettleAPInvoiceByPaymentRunParams{
				ID:          it.ApInvoiceID,
				InvoiceDate: it.InvoiceDate,
				PayAmount:   it.PayAmount,
				UpdatedBy:   &actor,
			}); err != nil {
				return httpx.MapDBError(err, "")
			}
		}
		newVer, err := qt.ExecutePaymentRun(ctx, apdb.ExecutePaymentRunParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &actor,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "payment run berubah secara bersamaan")
			}
			return httpx.MapDBError(err, "")
		}
		payload, _ := json.Marshal(map[string]any{
			"runNo":        row.RunNo,
			"currencyCode": row.CurrencyCode,
			"totalAmount":  platform.FormatNumeric(row.TotalAmount, 4),
			"invoiceCount": row.InvoiceCount,
		})
		if err := qt.InsertOutbox(ctx, apdb.InsertOutboxParams{
			AggregateType:  "PaymentRun",
			AggregateID:    id,
			EventType:      "ap.payment_run.executed",
			Payload:        payload,
			OrganizationID: row.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		row.Status = "Executed"
		row.RowVersion = newVer
		out = toPaymentRunDTO(apdb.CreatePaymentRunRow(row), nil)
		return nil
	})
	return out, err
}

func toPaymentRunItemDTO(it apdb.CreatePaymentRunItemRow) PaymentRunItemDTO {
	return PaymentRunItemDTO{
		ID:           it.ID.String(),
		PaymentRunID: it.PaymentRunID.String(),
		ApInvoiceID:  it.ApInvoiceID.String(),
		InvoiceDate:  platform.FormatDate(it.InvoiceDate),
		InvoiceNo:    it.InvoiceNo,
		VendorID:     it.VendorID.String(),
		DueDate:      platform.FormatDate(it.DueDate),
		PayAmount:    platform.FormatNumeric(it.PayAmount, 4),
		Selected:     it.Selected,
		RowVersion:   it.RowVersion,
	}
}

func toPaymentRunDTO(r apdb.CreatePaymentRunRow, items []PaymentRunItemDTO) PaymentRunDTO {
	var bankStr string
	if r.BankAccountID != nil {
		bankStr = r.BankAccountID.String()
	}
	return PaymentRunDTO{
		ID:            r.ID.String(),
		RunNo:         r.RunNo,
		RunDate:       platform.FormatDate(r.RunDate),
		DueDateCutoff: platform.FormatDate(r.DueDateCutoff),
		BankAccountID: bankStr,
		CurrencyCode:  r.CurrencyCode,
		Status:        r.Status,
		TotalAmount:   platform.FormatNumeric(r.TotalAmount, 4),
		InvoiceCount:  r.InvoiceCount,
		CreatedBy:     r.CreatedBy.String(),
		RowVersion:    r.RowVersion,
		Items:         items,
	}
}
