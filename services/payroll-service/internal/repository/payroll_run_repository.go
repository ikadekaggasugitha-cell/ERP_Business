package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/payrolldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type PayrollResultLineDTO struct {
	ID            uuid.UUID `json:"id"`
	ComponentCode string    `json:"componentCode"`
	Amount        string    `json:"amount"`
}

type StatutoryContributionDTO struct {
	ID               uuid.UUID `json:"id"`
	ContributionType string    `json:"contributionType"`
	EmployeeAmount   string    `json:"employeeAmount"`
	EmployerAmount   string    `json:"employerAmount"`
}

type PayrollResultDTO struct {
	ID                     uuid.UUID                  `json:"id"`
	EmployeeID             uuid.UUID                  `json:"employeeId"`
	GrossAmount            string                     `json:"grossAmount"`
	DeductionAmount        string                     `json:"deductionAmount"`
	TaxAmount              string                     `json:"taxAmount"`
	NetAmount              string                     `json:"netAmount"`
	RowVersion             int32                      `json:"rowVersion"`
	Lines                  []PayrollResultLineDTO     `json:"lines,omitempty"`
	StatutoryContributions []StatutoryContributionDTO `json:"statutoryContributions,omitempty"`
}

type PayrollRunDetail struct {
	ID             uuid.UUID          `json:"id"`
	OrganizationID uuid.UUID          `json:"organizationId"`
	RunNo          string             `json:"runNo"`
	PeriodMonth    int32              `json:"periodMonth"`
	PeriodYear     int32              `json:"periodYear"`
	Status         string             `json:"status"`
	GLJournalRef   string             `json:"glJournalRef,omitempty"`
	CorrelationID  uuid.UUID          `json:"correlationId"`
	RowVersion     int32              `json:"rowVersion"`
	Results        []PayrollResultDTO `json:"results,omitempty"`
}

type PayrollRunRepository struct {
	db         *platform.DB
	q          *payrolldb.Queries
	piiKeyring *platform.PIIKeyring
}

func NewPayrollRunRepository(db *platform.DB, piiKeyring *platform.PIIKeyring) *PayrollRunRepository {
	var q *payrolldb.Queries
	if db != nil && db.Pool != nil {
		q = payrolldb.New(db.Pool)
	}
	return &PayrollRunRepository{db: db, q: q, piiKeyring: piiKeyring}
}

func (r *PayrollRunRepository) CreateRun(ctx context.Context, scope []uuid.UUID, orgID uuid.UUID, runNo string, month, year int32, corrID, createdBy uuid.UUID) (PayrollRunDetail, error) {
	var out PayrollRunDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, err := r.q.WithTx(tx).CreatePayrollRun(ctx, payrolldb.CreatePayrollRunParams{
			OrganizationID: orgID,
			RunNo:          runNo,
			PeriodMonth:    month,
			PeriodYear:     year,
			CorrelationID:  corrID,
			CreatedBy:      createdBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "runNo sudah digunakan")
		}
		out = PayrollRunDetail{
			ID:             row.ID,
			OrganizationID: row.OrganizationID,
			RunNo:          row.RunNo,
			PeriodMonth:    row.PeriodMonth,
			PeriodYear:     row.PeriodYear,
			Status:         row.Status,
			CorrelationID:  row.CorrelationID,
			RowVersion:     row.RowVersion,
		}
		if row.GlJournalRef != nil {
			out.GLJournalRef = *row.GlJournalRef
		}
		return nil
	})
	return out, err
}

func (r *PayrollRunRepository) GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (PayrollRunDetail, error) {
	var out PayrollRunDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		run, err := qt.GetPayrollRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payroll run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		out, err = r.loadDetail(ctx, qt, run)
		return err
	})
	return out, err
}

func (r *PayrollRunRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]payrolldb.ListPayrollRunsRow, int64, error) {
	var items []payrolldb.ListPayrollRunsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountPayrollRuns(ctx, status)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		items, err = qt.ListPayrollRuns(ctx, payrolldb.ListPayrollRunsParams{
			Limit:  limit,
			Offset: offset,
			Status: status,
		})
		return httpx.MapDBError(err, "")
	})
	return items, total, err
}

func (r *PayrollRunRepository) DeleteDraft(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy uuid.UUID) error {
	return r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		run, err := qt.GetPayrollRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payroll run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if run.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "hanya payroll run Draft yang dapat dihapus")
		}
		if run.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		n, err := qt.SoftDeleteDraftPayrollRun(ctx, payrolldb.SoftDeleteDraftPayrollRunParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &updatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if n == 0 {
			return httpx.Conflict("VERSION_CONFLICT", "payroll run gagal dihapus")
		}
		return nil
	})
}

func (r *PayrollRunRepository) ConsumeEmployeeUpdated(ctx context.Context, orgID, eventID, employeeID uuid.UUID, eventType, employeeNo, status string) error {
	return r.db.WithOrgScope(ctx, []uuid.UUID{orgID}, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		n, err := qt.MarkEventProcessed(ctx, payrolldb.MarkEventProcessedParams{
			EventID:   eventID,
			EventType: eventType,
		})
		if err != nil || n == 0 {
			return err
		}
		return qt.UpsertEmployeeCache(ctx, payrolldb.UpsertEmployeeCacheParams{
			OrganizationID: orgID,
			EmployeeID:     employeeID,
			EmployeeNo:     employeeNo,
			Status:         status,
		})
	})
}

func (r *PayrollRunRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, batch)
		if err != nil {
			return nil, err
		}
		items := make([]eventbus.OutboxItem, len(rows))
		for i, row := range rows {
			items[i] = eventbus.OutboxItem{
				Envelope: eventbus.Envelope{
					EventID:        row.ID.String(),
					EventType:      row.EventType,
					AggregateType:  row.AggregateType,
					AggregateID:    row.AggregateID.String(),
					OccurredAt:     row.CreatedAt.Time,
					CorrelationID:  row.CorrelationID.String(),
					OrganizationID: row.OrganizationID.String(),
					SchemaVersion:  "v1",
					Data:           row.Payload,
				},
				Mark: func(ctx context.Context) error {
					return q.MarkOutboxPublished(ctx, payrolldb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
