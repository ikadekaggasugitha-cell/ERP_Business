package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
)

var ErrPartyNotFound = errors.New("party tidak ditemukan")

func ValidPartyRoleCode(code string) bool {
	switch code {
	case "CUSTOMER", "VENDOR", "EMPLOYEE", "BANK":
		return true
	default:
		return false
	}
}

func ValidPartnerFunctionCode(code string) bool {
	switch code {
	case "SOLD_TO", "SHIP_TO", "BILL_TO", "PAYER":
		return true
	default:
		return false
	}
}

func ensurePartyExists(ctx context.Context, q *masterdatadb.Queries, partyID uuid.UUID) error {
	if _, err := q.GetParty(ctx, partyID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPartyNotFound
		}
		return err
	}
	return nil
}

func (r *PartyRepository) CreatePartyRoleAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreatePartyRoleParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartyRoleRow, error) {
	var created masterdatadb.CreatePartyRoleRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if e := ensurePartyExists(ctx, q, arg.PartyID); e != nil {
			return e
		}
		var e error
		if created, e = q.CreatePartyRole(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PartyRepository) ListPartyRoles(ctx context.Context, scope []uuid.UUID, partyID uuid.UUID) ([]masterdatadb.ListPartyRolesRow, error) {
	var rows []masterdatadb.ListPartyRolesRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if e := ensurePartyExists(ctx, q, partyID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListPartyRoles(ctx, partyID)
		return e
	})
	return rows, err
}

func (r *PartyRepository) GetPartyRole(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetPartyRoleRow, error) {
	var out masterdatadb.GetPartyRoleRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetPartyRole(ctx, id)
		return e
	})
	return out, err
}

func (r *PartyRepository) DeletePartyRoleAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeletePartyRoleParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeletePartyRole(ctx, arg); e != nil || n == 0 {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}

func (r *PartyRepository) CreatePartnerFunctionAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreatePartnerFunctionParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartnerFunctionRow, error) {
	var created masterdatadb.CreatePartnerFunctionRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if e := ensurePartyExists(ctx, q, arg.PartyID); e != nil {
			return e
		}
		if e := ensurePartyExists(ctx, q, arg.PartnerID); e != nil {
			return e
		}
		if arg.IsDefault {
			if e := q.ClearDefaultPartnerFunction(ctx, masterdatadb.ClearDefaultPartnerFunctionParams{
				OrganizationID: arg.OrganizationID,
				PartyID:        arg.PartyID,
				FunctionCode:   arg.FunctionCode,
				UpdatedBy:      &arg.CreatedBy,
			}); e != nil {
				return e
			}
		}
		var e error
		if created, e = q.CreatePartnerFunction(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PartyRepository) ListPartnerFunctions(ctx context.Context, scope []uuid.UUID, arg masterdatadb.ListPartnerFunctionsParams) ([]masterdatadb.ListPartnerFunctionsRow, error) {
	var rows []masterdatadb.ListPartnerFunctionsRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if e := ensurePartyExists(ctx, q, arg.PartyID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListPartnerFunctions(ctx, arg)
		return e
	})
	return rows, err
}

func (r *PartyRepository) GetPartnerFunction(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetPartnerFunctionRow, error) {
	var out masterdatadb.GetPartnerFunctionRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetPartnerFunction(ctx, id)
		return e
	})
	return out, err
}

func (r *PartyRepository) DeletePartnerFunctionAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeletePartnerFunctionParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeletePartnerFunction(ctx, arg); e != nil || n == 0 {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}
