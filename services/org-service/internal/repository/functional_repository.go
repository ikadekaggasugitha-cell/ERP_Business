package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/org-service/internal/orgdb"
)

var (
	ErrFunctionalUnitInUse             = errors.New("functional unit masih dipakai assignment aktif")
	ErrFunctionalUnitNotFound          = errors.New("functional unit tidak ditemukan")
	ErrFunctionalAssignmentPairInvalid = errors.New("assignmentType tidak sesuai dengan tipe unit source/target")
)

// functionalAssignmentPairs maps each assignment type to its required
// (source unit_type, target unit_type) pair.
var functionalAssignmentPairs = map[string][2]string{
	"COMPANY_CODE_CONTROLLING_AREA":    {"COMPANY_CODE", "CONTROLLING_AREA"},
	"COMPANY_CODE_CREDIT_CONTROL_AREA": {"COMPANY_CODE", "CREDIT_CONTROL_AREA"},
	"COMPANY_CODE_PLANT":               {"COMPANY_CODE", "PLANT"},
	"PLANT_STORAGE_LOCATION":           {"PLANT", "STORAGE_LOCATION"},
	"PLANT_PURCHASING_ORG":             {"PLANT", "PURCHASING_ORG"},
	"PLANT_SALES_ORG":                  {"PLANT", "SALES_ORG"},
	"PLANT_SHIPPING_POINT":             {"PLANT", "SHIPPING_POINT"},
	"SALES_ORG_DISTRIBUTION_CHANNEL":   {"SALES_ORG", "DISTRIBUTION_CHANNEL"},
}

func ValidFunctionalUnitType(unitType string) bool {
	switch unitType {
	case "COMPANY_CODE", "CONTROLLING_AREA", "CREDIT_CONTROL_AREA", "PLANT",
		"STORAGE_LOCATION", "PURCHASING_ORG", "SALES_ORG", "DISTRIBUTION_CHANNEL",
		"SHIPPING_POINT":
		return true
	default:
		return false
	}
}

func ValidFunctionalAssignmentType(assignmentType string) bool {
	_, ok := functionalAssignmentPairs[assignmentType]
	return ok
}

func FunctionalAssignmentPair(assignmentType string) (sourceType, targetType string, ok bool) {
	pair, ok := functionalAssignmentPairs[assignmentType]
	if !ok {
		return "", "", false
	}
	return pair[0], pair[1], true
}

func (r *OrganizationRepository) CreateFunctionalUnitAndEmit(ctx context.Context, scope []uuid.UUID, arg orgdb.CreateFunctionalUnitParams, ev orgdb.InsertOutboxParams) (orgdb.CreateFunctionalUnitRow, error) {
	var out orgdb.CreateFunctionalUnitRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateFunctionalUnit(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *OrganizationRepository) ListFunctionalUnitsWithCount(ctx context.Context, scope []uuid.UUID, arg orgdb.ListFunctionalUnitsParams) ([]orgdb.ListFunctionalUnitsRow, int64, error) {
	var rows []orgdb.ListFunctionalUnitsRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListFunctionalUnits(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountFunctionalUnits(ctx, orgdb.CountFunctionalUnitsParams{
			UnitType:          arg.UnitType,
			OrganizationRefID: arg.OrganizationRefID,
		})
		return e
	})
	return rows, total, err
}

func (r *OrganizationRepository) GetFunctionalUnit(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (orgdb.GetFunctionalUnitRow, error) {
	var out orgdb.GetFunctionalUnitRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetFunctionalUnit(ctx, id)
		return e
	})
	return out, err
}

func (r *OrganizationRepository) UpdateFunctionalUnitAndEmit(ctx context.Context, scope []uuid.UUID, arg orgdb.UpdateFunctionalUnitParams, ev orgdb.InsertOutboxParams) (orgdb.UpdateFunctionalUnitRow, error) {
	var out orgdb.UpdateFunctionalUnitRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.UpdateFunctionalUnit(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *OrganizationRepository) DeleteFunctionalUnitAndEmit(ctx context.Context, scope []uuid.UUID, arg orgdb.DeleteFunctionalUnitParams, ev orgdb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		inUse, err := q.CountActiveFunctionalAssignmentsForUnit(ctx, arg.ID)
		if err != nil {
			return err
		}
		if inUse > 0 {
			return ErrFunctionalUnitInUse
		}
		if n, err = q.DeleteFunctionalUnit(ctx, arg); err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}

func (r *OrganizationRepository) CreateFunctionalAssignmentAndEmit(ctx context.Context, scope []uuid.UUID, arg orgdb.CreateFunctionalAssignmentParams, ev orgdb.InsertOutboxParams) (orgdb.CreateFunctionalAssignmentRow, error) {
	var out orgdb.CreateFunctionalAssignmentRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		source, err := q.GetFunctionalUnit(ctx, arg.SourceUnitID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrFunctionalUnitNotFound
			}
			return err
		}
		target, err := q.GetFunctionalUnit(ctx, arg.TargetUnitID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrFunctionalUnitNotFound
			}
			return err
		}
		expectedSource, expectedTarget, ok := FunctionalAssignmentPair(arg.AssignmentType)
		if !ok || source.UnitType != expectedSource || target.UnitType != expectedTarget || source.ID == target.ID {
			return ErrFunctionalAssignmentPairInvalid
		}
		if out, err = q.CreateFunctionalAssignment(ctx, arg); err != nil {
			return err
		}
		ev.AggregateID = out.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *OrganizationRepository) ListFunctionalAssignmentsWithCount(ctx context.Context, scope []uuid.UUID, arg orgdb.ListFunctionalAssignmentsParams) ([]orgdb.ListFunctionalAssignmentsRow, int64, error) {
	var rows []orgdb.ListFunctionalAssignmentsRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListFunctionalAssignments(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountFunctionalAssignments(ctx, orgdb.CountFunctionalAssignmentsParams{
			AssignmentType: arg.AssignmentType,
			SourceUnitID:   arg.SourceUnitID,
			TargetUnitID:   arg.TargetUnitID,
		})
		return e
	})
	return rows, total, err
}

func (r *OrganizationRepository) GetFunctionalAssignment(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (orgdb.GetFunctionalAssignmentRow, error) {
	var out orgdb.GetFunctionalAssignmentRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetFunctionalAssignment(ctx, id)
		return e
	})
	return out, err
}

func (r *OrganizationRepository) DeleteFunctionalAssignmentAndEmit(ctx context.Context, scope []uuid.UUID, arg orgdb.DeleteFunctionalAssignmentParams, ev orgdb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeleteFunctionalAssignment(ctx, arg); e != nil {
			return e
		}
		if n == 0 {
			return nil
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}
