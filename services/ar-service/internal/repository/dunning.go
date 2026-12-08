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

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/ardb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type DunningNoticeDTO struct {
	ID            string `json:"id"`
	DunningRunID  string `json:"dunningRunId"`
	CustomerID    string `json:"customerId"`
	ArInvoiceID   string `json:"arInvoiceId"`
	InvoiceNo     string `json:"invoiceNo"`
	DueDate       string `json:"dueDate"`
	DaysOverdue   int32  `json:"daysOverdue"`
	DunningLevel  int32  `json:"dunningLevel"`
	OverdueAmount string `json:"overdueAmount"`
	CurrencyCode  string `json:"currencyCode"`
	Status        string `json:"status"`
	RowVersion    int32  `json:"rowVersion"`
}

type DunningRunDTO struct {
	ID                 string             `json:"id"`
	RunNo              string             `json:"runNo"`
	RunDate            string             `json:"runDate"`
	Status             string             `json:"status"`
	TotalNotices       int32              `json:"totalNotices"`
	TotalOverdueAmount string             `json:"totalOverdueAmount"`
	RowVersion         int32              `json:"rowVersion"`
	Notices            []DunningNoticeDTO `json:"notices,omitempty"`
}

func ComputeDunningLevel(daysOverdue int32) int32 {
	switch {
	case daysOverdue > 60:
		return 3
	case daysOverdue > 30:
		return 2
	default:
		return 1
	}
}

func (r *InvoiceRepository) GenerateDunningRun(ctx context.Context, scope []uuid.UUID, orgID, actor uuid.UUID, runNo string, runDate pgtype.Date) (DunningRunDTO, error) {
	var out DunningRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		overdue, err := qt.ListOverdueInvoicesForDunning(ctx, runDate)
		if err != nil {
			return httpx.MapDBError(err, "")
		}

		totRat := new(big.Rat)
		for _, inv := range overdue {
			if rAmt := platform.NumericToRat(inv.OutstandingAmount); rAmt != nil {
				totRat.Add(totRat, rAmt)
			}
		}
		totNum, err := platform.RatToNumeric(totRat, 4)
		if err != nil {
			return httpx.BadRequest("gagal menghitung total tunggakan")
		}

		runRow, err := qt.CreateDunningRun(ctx, ardb.CreateDunningRunParams{
			OrganizationID:     orgID,
			RunNo:              runNo,
			RunDate:            runDate,
			TotalNotices:       int32(len(overdue)),
			TotalOverdueAmount: totNum,
			CreatedBy:          actor,
		})
		if err != nil {
			return httpx.MapDBError(err, "runNo dunning sudah digunakan")
		}

		asOfUTC := runDate.Time.UTC().Truncate(24 * time.Hour)
		notices := make([]DunningNoticeDTO, 0, len(overdue))
		for _, inv := range overdue {
			dueUTC := inv.DueDate.Time.UTC().Truncate(24 * time.Hour)
			days := int32(asOfUTC.Sub(dueUTC).Hours() / 24)
			if days < 1 {
				days = 1
			}
			lvl := ComputeDunningLevel(days)
			nRow, err := qt.CreateDunningNotice(ctx, ardb.CreateDunningNoticeParams{
				OrganizationID: orgID,
				DunningRunID:   runRow.ID,
				CustomerID:     inv.CustomerID,
				ArInvoiceID:    inv.ID,
				InvoiceNo:      inv.InvoiceNo,
				DueDate:        inv.DueDate,
				DaysOverdue:    days,
				DunningLevel:   lvl,
				OverdueAmount:  inv.OutstandingAmount,
				CurrencyCode:   inv.CurrencyCode,
				CreatedBy:      actor,
			})
			if err != nil {
				return httpx.MapDBError(err, "")
			}
			notices = append(notices, toDunningNoticeDTO(nRow))
		}

		out = DunningRunDTO{
			ID:                 runRow.ID.String(),
			RunNo:              runRow.RunNo,
			RunDate:            platform.FormatDate(runRow.RunDate),
			Status:             runRow.Status,
			TotalNotices:       runRow.TotalNotices,
			TotalOverdueAmount: platform.FormatNumeric(runRow.TotalOverdueAmount, 4),
			RowVersion:         runRow.RowVersion,
			Notices:            notices,
		}
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) ListDunningRuns(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]DunningRunDTO, int64, error) {
	var out []DunningRunDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountDunningRuns(ctx)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		rows, err := qt.ListDunningRuns(ctx, ardb.ListDunningRunsParams{Limit: limit, Offset: offset})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = make([]DunningRunDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, DunningRunDTO{
				ID:                 row.ID.String(),
				RunNo:              row.RunNo,
				RunDate:            platform.FormatDate(row.RunDate),
				Status:             row.Status,
				TotalNotices:       row.TotalNotices,
				TotalOverdueAmount: platform.FormatNumeric(row.TotalOverdueAmount, 4),
				RowVersion:         row.RowVersion,
			})
		}
		return nil
	})
	return out, total, err
}

func (r *InvoiceRepository) GetDunningRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (DunningRunDTO, error) {
	var out DunningRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		row, err := qt.GetDunningRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("dunning run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		noticeRows, err := qt.ListDunningNoticesByRun(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		notices := make([]DunningNoticeDTO, 0, len(noticeRows))
		for _, n := range noticeRows {
			notices = append(notices, toDunningNoticeDTO(ardb.CreateDunningNoticeRow(n)))
		}
		out = DunningRunDTO{
			ID:                 row.ID.String(),
			RunNo:              row.RunNo,
			RunDate:            platform.FormatDate(row.RunDate),
			Status:             row.Status,
			TotalNotices:       row.TotalNotices,
			TotalOverdueAmount: platform.FormatNumeric(row.TotalOverdueAmount, 4),
			RowVersion:         row.RowVersion,
			Notices:            notices,
		}
		return nil
	})
	return out, err
}

func (r *InvoiceRepository) SendDunningRun(ctx context.Context, scope []uuid.UUID, id, actor, corrID uuid.UUID) (DunningRunDTO, error) {
	var out DunningRunDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		runRow, err := qt.GetDunningRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("dunning run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if runRow.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "hanya dunning run berstatus Draft yang dapat dikirim")
		}
		newVer, err := qt.MarkDunningRunSent(ctx, ardb.MarkDunningRunSentParams{
			ID:        id,
			UpdatedBy: &actor,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if err := qt.MarkDunningNoticesSent(ctx, ardb.MarkDunningNoticesSentParams{
			DunningRunID: id,
			UpdatedBy:    &actor,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		payload, _ := json.Marshal(map[string]any{
			"runNo":              runRow.RunNo,
			"runDate":            platform.FormatDate(runRow.RunDate),
			"totalNotices":       runRow.TotalNotices,
			"totalOverdueAmount": platform.FormatNumeric(runRow.TotalOverdueAmount, 4),
		})
		if err := qt.InsertOutbox(ctx, ardb.InsertOutboxParams{
			AggregateType:  "DunningRun",
			AggregateID:    id,
			EventType:      "ar.dunning.sent",
			Payload:        payload,
			OrganizationID: runRow.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out = DunningRunDTO{
			ID:                 runRow.ID.String(),
			RunNo:              runRow.RunNo,
			RunDate:            platform.FormatDate(runRow.RunDate),
			Status:             "Sent",
			TotalNotices:       runRow.TotalNotices,
			TotalOverdueAmount: platform.FormatNumeric(runRow.TotalOverdueAmount, 4),
			RowVersion:         newVer,
		}
		return nil
	})
	return out, err
}

func toDunningNoticeDTO(n ardb.CreateDunningNoticeRow) DunningNoticeDTO {
	return DunningNoticeDTO{
		ID:            n.ID.String(),
		DunningRunID:  n.DunningRunID.String(),
		CustomerID:    n.CustomerID.String(),
		ArInvoiceID:   n.ArInvoiceID.String(),
		InvoiceNo:     n.InvoiceNo,
		DueDate:       platform.FormatDate(n.DueDate),
		DaysOverdue:   n.DaysOverdue,
		DunningLevel:  n.DunningLevel,
		OverdueAmount: platform.FormatNumeric(n.OverdueAmount, 4),
		CurrencyCode:  n.CurrencyCode,
		Status:        n.Status,
		RowVersion:    n.RowVersion,
	}
}
