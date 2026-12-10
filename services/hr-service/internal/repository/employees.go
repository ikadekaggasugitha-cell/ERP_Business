package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *EmployeeRepository) CreateAndEmit(ctx context.Context, scope []uuid.UUID, in CreateEmployeeInput) (EmployeeDTO, error) {
	enc, err := r.encryptPII(in.FullName, in.NationalID, in.DateOfBirth, in.Email)
	if err != nil {
		return EmployeeDTO{}, err
	}
	var out EmployeeDTO
	err = r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		row, err := qt.CreateEmployee(ctx, hrdb.CreateEmployeeParams{
			OrganizationID:      in.OrganizationID,
			EmployeeNo:          in.EmployeeNo,
			FullName:            enc.FullName,
			NationalID:          enc.NationalID,
			DateOfBirth:         pgtype.Date{},
			Email:               enc.Email,
			HireDate:            in.HireDate,
			UserRefID:           in.UserRefID,
			EncryptedFullName:   enc.EncryptedFullName,
			EncryptedNationalID: enc.EncryptedNationalID,
			EncryptedDob:        enc.EncryptedDob,
			EncryptedEmail:      enc.EncryptedEmail,
			NationalIDHash:      enc.NationalIDHash,
			CreatedBy:           in.CreatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "employeeNo atau nationalId sudah digunakan")
		}
		payload, err := json.Marshal(map[string]any{
			"employeeId": row.ID.String(),
			"employeeNo": row.EmployeeNo,
			"status":     row.Status,
			"hireDate":   platform.FormatDate(row.HireDate),
		})
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, hrdb.InsertOutboxParams{
			AggregateType:  "Employee",
			AggregateID:    row.ID,
			EventType:      "hr.employee.updated",
			Payload:        payload,
			OrganizationID: row.OrganizationID,
			CorrelationID:  in.CorrelationID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out, err = r.toDTO(
			row.ID, row.OrganizationID, row.EmployeeNo, row.FullName,
			row.EncryptedFullName, row.EncryptedNationalID, row.EncryptedDob, row.EncryptedEmail,
			row.DateOfBirth, row.Email, row.HireDate, row.Status, row.UserRefID, row.RowVersion,
		)
		return err
	})
	return out, err
}

func (r *EmployeeRepository) GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (EmployeeDTO, error) {
	var out EmployeeDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, err := r.q.WithTx(tx).GetEmployee(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		out, err = r.toDTO(
			row.ID, row.OrganizationID, row.EmployeeNo, row.FullName,
			row.EncryptedFullName, row.EncryptedNationalID, row.EncryptedDob, row.EncryptedEmail,
			row.DateOfBirth, row.Email, row.HireDate, row.Status, row.UserRefID, row.RowVersion,
		)
		return err
	})
	return out, err
}

func (r *EmployeeRepository) FindByNationalID(ctx context.Context, scope []uuid.UUID, nationalID string) (EmployeeDTO, error) {
	var out EmployeeDTO
	hashes := r.piiKeyring.HashLookupCandidates(nationalID)
	if len(hashes) == 0 {
		return out, httpx.BadRequest("nationalId tidak boleh kosong")
	}
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		for _, h := range hashes {
			hash := h
			row, err := qt.GetEmployeeByNationalIDHash(ctx, &hash)
			if err == nil {
				out, err = r.toDTO(
					row.ID, row.OrganizationID, row.EmployeeNo, row.FullName,
					row.EncryptedFullName, row.EncryptedNationalID, row.EncryptedDob, row.EncryptedEmail,
					row.DateOfBirth, row.Email, row.HireDate, row.Status, row.UserRefID, row.RowVersion,
				)
				return err
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return httpx.MapDBError(err, "")
			}
		}
		return httpx.NotFound("employee tidak ditemukan")
	})
	return out, err
}

func (r *EmployeeRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]EmployeeDTO, int64, error) {
	var items []EmployeeDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountEmployees(ctx, status)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		rows, err := qt.ListEmployees(ctx, hrdb.ListEmployeesParams{
			Limit:  limit,
			Offset: offset,
			Status: status,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		items = make([]EmployeeDTO, 0, len(rows))
		for _, row := range rows {
			dto, err := r.toDTO(
				row.ID, row.OrganizationID, row.EmployeeNo, row.FullName,
				row.EncryptedFullName, row.EncryptedNationalID, row.EncryptedDob, row.EncryptedEmail,
				row.DateOfBirth, row.Email, row.HireDate, row.Status, row.UserRefID, row.RowVersion,
			)
			if err != nil {
				return err
			}
			items = append(items, dto)
		}
		return nil
	})
	return items, total, err
}

func (r *EmployeeRepository) UpdateAndEmit(ctx context.Context, scope []uuid.UUID, in UpdateEmployeeInput) (EmployeeDTO, error) {
	enc, err := r.encryptPII(in.FullName, in.NationalID, in.DateOfBirth, in.Email)
	if err != nil {
		return EmployeeDTO{}, err
	}
	var out EmployeeDTO
	err = r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, err := qt.GetEmployee(ctx, in.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if cur.RowVersion != in.RowVersion {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		// Preserve existing PII/metadata when omitted on update (GET returns masked nationalId).
		if strings.TrimSpace(in.NationalID) == "" {
			enc.NationalID = cur.NationalID
			enc.EncryptedNationalID = cur.EncryptedNationalID
			enc.NationalIDHash = cur.NationalIDHash
		}
		if strings.TrimSpace(in.DateOfBirth) == "" {
			enc.EncryptedDob = cur.EncryptedDob
		}
		if strings.TrimSpace(in.Email) == "" {
			enc.Email = cur.Email
			enc.EncryptedEmail = cur.EncryptedEmail
		}
		userRef := in.UserRefID
		if userRef == nil {
			userRef = cur.UserRefID
		}
		if _, err := qt.UpdateEmployee(ctx, hrdb.UpdateEmployeeParams{
			ID:                  in.ID,
			RowVersion:          in.RowVersion,
			FullName:            enc.FullName,
			NationalID:          enc.NationalID,
			Email:               enc.Email,
			EncryptedFullName:   enc.EncryptedFullName,
			EncryptedNationalID: enc.EncryptedNationalID,
			EncryptedDob:        enc.EncryptedDob,
			EncryptedEmail:      enc.EncryptedEmail,
			NationalIDHash:      enc.NationalIDHash,
			UserRefID:           userRef,
			UpdatedBy:           &in.UpdatedBy,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "employee berubah saat diperbarui")
			}
			return httpx.MapDBError(err, "nationalId sudah digunakan")
		}
		row, err := qt.GetEmployee(ctx, in.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		payload, err := json.Marshal(map[string]any{
			"employeeId": row.ID.String(),
			"employeeNo": row.EmployeeNo,
			"status":     row.Status,
			"hireDate":   platform.FormatDate(row.HireDate),
		})
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, hrdb.InsertOutboxParams{
			AggregateType:  "Employee",
			AggregateID:    row.ID,
			EventType:      "hr.employee.updated",
			Payload:        payload,
			OrganizationID: row.OrganizationID,
			CorrelationID:  in.CorrelationID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out, err = r.toDTO(
			row.ID, row.OrganizationID, row.EmployeeNo, row.FullName,
			row.EncryptedFullName, row.EncryptedNationalID, row.EncryptedDob, row.EncryptedEmail,
			row.DateOfBirth, row.Email, row.HireDate, row.Status, row.UserRefID, row.RowVersion,
		)
		return err
	})
	return out, err
}

func (r *EmployeeRepository) TerminateAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy, corrID uuid.UUID) (EmployeeDTO, error) {
	var out EmployeeDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, err := qt.GetEmployee(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if cur.Status != "Active" {
			return httpx.Conflict("INVALID_STATE", "hanya employee berstatus Active yang dapat diterminasi")
		}
		if cur.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		newVer, err := qt.TerminateEmployee(ctx, hrdb.TerminateEmployeeParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &updatedBy,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "employee gagal diterminasi karena perubahan paralel")
			}
			return httpx.MapDBError(err, "")
		}
		cur.Status = "Terminated"
		cur.RowVersion = newVer

		payload, err := json.Marshal(map[string]any{
			"employeeId": cur.ID.String(),
			"employeeNo": cur.EmployeeNo,
			"status":     "Terminated",
			"hireDate":   platform.FormatDate(cur.HireDate),
		})
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, hrdb.InsertOutboxParams{
			AggregateType:  "Employee",
			AggregateID:    cur.ID,
			EventType:      "hr.employee.updated",
			Payload:        payload,
			OrganizationID: cur.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out, err = r.toDTO(
			cur.ID, cur.OrganizationID, cur.EmployeeNo, cur.FullName,
			cur.EncryptedFullName, cur.EncryptedNationalID, cur.EncryptedDob, cur.EncryptedEmail,
			cur.DateOfBirth, cur.Email, cur.HireDate, cur.Status, cur.UserRefID, cur.RowVersion,
		)
		return err
	})
	return out, err
}

func (r *EmployeeRepository) Delete(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy uuid.UUID) error {
	return r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, err := qt.GetEmployee(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if cur.Status == "Active" {
			return httpx.Conflict("INVALID_STATE", "karyawan berstatus Active harus diterminasi terlebih dahulu sebelum dihapus")
		}
		if cur.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		activeEmp, err := qt.CountActiveEmploymentsByEmployee(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if activeEmp > 0 {
			return httpx.Conflict("HAS_ACTIVE_EMPLOYMENT", "karyawan masih memiliki penugasan kerja aktif")
		}
		n, err := qt.SoftDeleteEmployee(ctx, hrdb.SoftDeleteEmployeeParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &updatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if n == 0 {
			return httpx.Conflict("VERSION_CONFLICT", "employee gagal dihapus")
		}
		return nil
	})
}
