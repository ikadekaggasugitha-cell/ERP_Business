package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type LeaveRequestDTO struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organizationId"`
	EmployeeID     uuid.UUID  `json:"employeeId"`
	LeaveType      string     `json:"leaveType"`
	StartDate      string     `json:"startDate"`
	EndDate        string     `json:"endDate"`
	DaysCount      int        `json:"daysCount"`
	Reason         string     `json:"reason,omitempty"`
	Status         string     `json:"status"`
	CreatedBy      uuid.UUID  `json:"createdBy"`
	ApprovedBy     *uuid.UUID `json:"approvedBy,omitempty"`
	CreatedAt      string     `json:"createdAt"`
}

type AttendanceLogDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	EmployeeID     uuid.UUID `json:"employeeId"`
	LogDate        string    `json:"logDate"`
	Status         string    `json:"status"`
	ClockIn        string    `json:"clockIn,omitempty"`
	ClockOut       string    `json:"clockOut,omitempty"`
	Notes          string    `json:"notes,omitempty"`
	CreatedBy      uuid.UUID `json:"createdBy"`
}

func formatTS(ts pgtype.Timestamptz) string {
	if !ts.Valid {
		return ""
	}
	return ts.Time.UTC().Format(time.RFC3339)
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func leaveRowToDTO(
	id, orgID, empID uuid.UUID,
	leaveType string,
	startDate, endDate pgtype.Date,
	daysCount int32,
	reason *string,
	status string,
	createdBy uuid.UUID,
	approvedBy *uuid.UUID,
	createdAt pgtype.Timestamptz,
) LeaveRequestDTO {
	return LeaveRequestDTO{
		ID:             id,
		OrganizationID: orgID,
		EmployeeID:     empID,
		LeaveType:      leaveType,
		StartDate:      platform.FormatDate(startDate),
		EndDate:        platform.FormatDate(endDate),
		DaysCount:      int(daysCount),
		Reason:         derefStr(reason),
		Status:         status,
		CreatedBy:      createdBy,
		ApprovedBy:     approvedBy,
		CreatedAt:      formatTS(createdAt),
	}
}

func (r *EmployeeRepository) CreateLeaveRequest(ctx context.Context, scope []uuid.UUID, in hrdb.CreateLeaveRequestParams) (LeaveRequestDTO, error) {
	var out LeaveRequestDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		if _, err := qt.GetEmployee(ctx, in.EmployeeID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		row, err := qt.CreateLeaveRequest(ctx, in)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = leaveRowToDTO(
			row.ID, row.OrganizationID, row.EmployeeID, row.LeaveType,
			row.StartDate, row.EndDate, row.DaysCount, row.Reason,
			row.Status, row.CreatedBy, row.ApprovedBy, row.CreatedAt,
		)
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) ListLeaveRequests(ctx context.Context, scope []uuid.UUID, empID *uuid.UUID, status *string) ([]LeaveRequestDTO, error) {
	var out []LeaveRequestDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		rows, err := r.q.WithTx(tx).ListLeaveRequests(ctx, hrdb.ListLeaveRequestsParams{
			EmployeeID: empID,
			Status:     status,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = make([]LeaveRequestDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, leaveRowToDTO(
				row.ID, row.OrganizationID, row.EmployeeID, row.LeaveType,
				row.StartDate, row.EndDate, row.DaysCount, row.Reason,
				row.Status, row.CreatedBy, row.ApprovedBy, row.CreatedAt,
			))
		}
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) ApproveLeaveRequest(ctx context.Context, scope []uuid.UUID, id, approver uuid.UUID, isSystemAdmin bool) (LeaveRequestDTO, error) {
	var out LeaveRequestDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		existing, err := qt.GetLeaveRequest(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("leave request tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if existing.Status != "Pending" {
			return httpx.Conflict("INVALID_STATE", "leave request tidak berstatus Pending")
		}
		if existing.CreatedBy == approver && !isSystemAdmin {
			return httpx.Forbidden("pembuat pengajuan cuti tidak dapat menyetujui pengajuannya sendiri (SoD)")
		}
		row, err := qt.ApproveLeaveRequest(ctx, hrdb.ApproveLeaveRequestParams{
			ID:         id,
			ApprovedBy: &approver,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("INVALID_STATE", "leave request tidak berstatus Pending")
			}
			return httpx.MapDBError(err, "")
		}
		out = leaveRowToDTO(
			row.ID, row.OrganizationID, row.EmployeeID, row.LeaveType,
			row.StartDate, row.EndDate, row.DaysCount, row.Reason,
			row.Status, row.CreatedBy, row.ApprovedBy, row.CreatedAt,
		)
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) CreateAttendanceLog(ctx context.Context, scope []uuid.UUID, in hrdb.CreateAttendanceLogParams) (AttendanceLogDTO, error) {
	var out AttendanceLogDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		if _, err := qt.GetEmployee(ctx, in.EmployeeID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		row, err := qt.CreateAttendanceLog(ctx, in)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = AttendanceLogDTO{
			ID:             row.ID,
			OrganizationID: row.OrganizationID,
			EmployeeID:     row.EmployeeID,
			LogDate:        platform.FormatDate(row.LogDate),
			Status:         row.Status,
			ClockIn:        derefStr(row.ClockIn),
			ClockOut:       derefStr(row.ClockOut),
			Notes:          derefStr(row.Notes),
			CreatedBy:      row.CreatedBy,
		}
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) ListAttendanceLogs(ctx context.Context, scope []uuid.UUID, empID *uuid.UUID, logDate pgtype.Date) ([]AttendanceLogDTO, error) {
	var out []AttendanceLogDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		rows, err := r.q.WithTx(tx).ListAttendanceLogs(ctx, hrdb.ListAttendanceLogsParams{
			EmployeeID: empID,
			LogDate:    logDate,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = make([]AttendanceLogDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, AttendanceLogDTO{
				ID:             row.ID,
				OrganizationID: row.OrganizationID,
				EmployeeID:     row.EmployeeID,
				LogDate:        platform.FormatDate(row.LogDate),
				Status:         row.Status,
				ClockIn:        derefStr(row.ClockIn),
				ClockOut:       derefStr(row.ClockOut),
				Notes:          derefStr(row.Notes),
				CreatedBy:      row.CreatedBy,
			})
		}
		return nil
	})
	return out, err
}

// OptStr exposes optional trimmed string pointer conversion cleanly.
func OptStr(v string) *string { return optStr(v) }
