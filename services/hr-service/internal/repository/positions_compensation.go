package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *EmployeeRepository) CreatePosition(ctx context.Context, scope []uuid.UUID, in hrdb.CreatePositionParams) (hrdb.CreatePositionRow, error) {
	var out hrdb.CreatePositionRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreatePosition(ctx, in)
		return httpx.MapDBError(e, "kode posisi sudah digunakan")
	})
	return out, err
}

func (r *EmployeeRepository) ListPositionsWithCount(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]hrdb.ListPositionsRow, int64, error) {
	var items []hrdb.ListPositionsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountPositions(ctx)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		items, err = qt.ListPositions(ctx, hrdb.ListPositionsParams{Limit: limit, Offset: offset})
		return httpx.MapDBError(err, "")
	})
	return items, total, err
}

func (r *EmployeeRepository) CreateEmployment(ctx context.Context, scope []uuid.UUID, in hrdb.CreateEmploymentParams) (hrdb.CreateEmploymentRow, error) {
	var out hrdb.CreateEmploymentRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateEmployment(ctx, in)
		return httpx.MapDBError(e, "")
	})
	return out, err
}

func (r *EmployeeRepository) ListEmploymentsByEmployee(ctx context.Context, scope []uuid.UUID, employeeID uuid.UUID) ([]hrdb.ListEmploymentsByEmployeeRow, error) {
	var items []hrdb.ListEmploymentsByEmployeeRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		items, e = r.q.WithTx(tx).ListEmploymentsByEmployee(ctx, employeeID)
		return httpx.MapDBError(e, "")
	})
	return items, err
}

func (r *EmployeeRepository) CreateCompensation(ctx context.Context, scope []uuid.UUID, in hrdb.CreateCompensationParams) (hrdb.CreateCompensationRow, error) {
	var out hrdb.CreateCompensationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		emp, e := qt.GetEmployee(ctx, in.EmployeeID)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		out, e = qt.CreateCompensation(ctx, in)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		payload, e := json.Marshal(map[string]any{
			"employeeId":    emp.ID.String(),
			"employeeNo":    emp.EmployeeNo,
			"status":        emp.Status,
			"componentCode": out.ComponentCode,
			"amount":        platform.FormatNumeric(out.Amount, 4),
			"effectiveFrom": platform.FormatDate(out.EffectiveFrom),
		})
		if e != nil {
			return e
		}
		if e := qt.InsertOutbox(ctx, hrdb.InsertOutboxParams{
			AggregateType:  "Employee",
			AggregateID:    emp.ID,
			EventType:      "hr.employee.updated",
			Payload:        payload,
			OrganizationID: emp.OrganizationID,
			CorrelationID:  uuid.New(),
		}); e != nil {
			return httpx.MapDBError(e, "")
		}
		after := map[string]any{
			"employeeId":    emp.ID.String(),
			"componentCode": out.ComponentCode,
			"amount":        platform.FormatNumeric(out.Amount, 4),
			"effectiveFrom": platform.FormatDate(out.EffectiveFrom),
		}
		changePayload, e := json.Marshal(map[string]any{
			"employeeId":    emp.ID.String(),
			"componentCode": out.ComponentCode,
			"amount":        platform.FormatNumeric(out.Amount, 4),
			"effectiveFrom": platform.FormatDate(out.EffectiveFrom),
			"changeType":    "I",
			"after":         after,
		})
		if e != nil {
			return e
		}
		if e := qt.InsertOutbox(ctx, hrdb.InsertOutboxParams{
			AggregateType:  "EmployeeCompensation",
			AggregateID:    out.ID,
			EventType:      "hr.compensation.updated",
			Payload:        changePayload,
			OrganizationID: emp.OrganizationID,
			CorrelationID:  uuid.New(),
		}); e != nil {
			return httpx.MapDBError(e, "")
		}
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) ListCompensationsByEmployee(ctx context.Context, scope []uuid.UUID, employeeID uuid.UUID) ([]hrdb.ListCompensationsByEmployeeRow, error) {
	var items []hrdb.ListCompensationsByEmployeeRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		items, e = r.q.WithTx(tx).ListCompensationsByEmployee(ctx, employeeID)
		return httpx.MapDBError(e, "")
	})
	return items, err
}
