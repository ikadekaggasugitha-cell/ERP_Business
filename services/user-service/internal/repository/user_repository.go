// Package repository owns user_db transactions (users, role/org assignments, outbox).
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/user-service/internal/userdb"
)

type UserRepository struct {
	db *platform.DB
	q  *userdb.Queries
}

func NewUserRepository(db *platform.DB) *UserRepository {
	return &UserRepository{db: db, q: userdb.New(db.Pool)}
}

func (r *UserRepository) CreateAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.CreateAppUserParams, ev userdb.InsertOutboxParams) (userdb.CreateAppUserRow, error) {
	var created userdb.CreateAppUserRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreateAppUser(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *UserRepository) ProvisionAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.CreateAppUserParams, assignments []userdb.CreateUserOrgAssignmentParams, ev userdb.InsertOutboxParams) (userdb.CreateAppUserRow, []userdb.CreateUserOrgAssignmentRow, error) {
	var created userdb.CreateAppUserRow
	outAssignments := make([]userdb.CreateUserOrgAssignmentRow, 0, len(assignments))
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreateAppUser(ctx, arg); e != nil {
			return e
		}
		for _, a := range assignments {
			a.UserID = created.ID
			row, ae := q.CreateUserOrgAssignment(ctx, a)
			if ae != nil {
				return ae
			}
			outAssignments = append(outAssignments, row)
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, outAssignments, err
}

func (r *UserRepository) GetByUsernameWithRoles(ctx context.Context, scope []uuid.UUID, username string) (userdb.UsrAppUser, []userdb.ListUserOrgAssignmentsRow, error) {
	var u userdb.UsrAppUser
	var roles []userdb.ListUserOrgAssignmentsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if u, e = q.GetAppUserByUsername(ctx, username); e != nil {
			return e
		}
		roles, e = q.ListUserOrgAssignments(ctx, u.ID)
		return e
	})
	return u, roles, err
}

func (r *UserRepository) GetWithRoles(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (userdb.UsrAppUser, []userdb.ListUserOrgAssignmentsRow, error) {
	var u userdb.UsrAppUser
	var roles []userdb.ListUserOrgAssignmentsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if u, e = q.GetAppUser(ctx, id); e != nil {
			return e
		}
		roles, e = q.ListUserOrgAssignments(ctx, id)
		return e
	})
	return u, roles, err
}

func (r *UserRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, arg userdb.ListAppUsersParams) ([]userdb.ListAppUsersRow, int64, error) {
	var rows []userdb.ListAppUsersRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListAppUsers(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountAppUsers(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

func (r *UserRepository) UpdateAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.UpdateAppUserParams, ev userdb.InsertOutboxParams) (userdb.UpdateAppUserRow, error) {
	var out userdb.UpdateAppUserRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.UpdateAppUser(ctx, arg); e != nil {
			return e
		}
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *UserRepository) ChangeStatusAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.ChangeUserStatusParams, ev userdb.InsertOutboxParams) (userdb.ChangeUserStatusRow, error) {
	var out userdb.ChangeUserStatusRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.ChangeUserStatus(ctx, arg); e != nil {
			return e
		}
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *UserRepository) DeleteUser(ctx context.Context, scope []uuid.UUID, arg userdb.DeleteAppUserParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteAppUser(ctx, arg)
		return e
	})
	return n, err
}

func (r *UserRepository) AssignRoleAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.CreateUserOrgAssignmentParams, ev userdb.InsertOutboxParams) (userdb.CreateUserOrgAssignmentRow, error) {
	var out userdb.CreateUserOrgAssignmentRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetAppUser(ctx, arg.UserID); e != nil {
			return e
		}
		var e error
		if out, e = q.CreateUserOrgAssignment(ctx, arg); e != nil {
			return e
		}
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *UserRepository) RemoveRoleAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.RemoveUserOrgAssignmentParams, ev userdb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.RemoveUserOrgAssignment(ctx, arg); e != nil {
			return e
		}
		if n == 1 {
			return q.InsertOutbox(ctx, ev)
		}
		return nil
	})
	return n, err
}

func (r *UserRepository) LinkIdentityAndEmit(ctx context.Context, scope []uuid.UUID, arg userdb.CreateUserIdentityParams, ev userdb.InsertOutboxParams) (userdb.CreateUserIdentityRow, error) {
	var out userdb.CreateUserIdentityRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetAppUser(ctx, arg.UserID); e != nil {
			return e
		}
		var e error
		if out, e = q.CreateUserIdentity(ctx, arg); e != nil {
			return e
		}
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *UserRepository) ListIdentities(ctx context.Context, scope []uuid.UUID, userID uuid.UUID) ([]userdb.ListUserIdentitiesRow, error) {
	var out []userdb.ListUserIdentitiesRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetAppUser(ctx, userID); e != nil {
			return e
		}
		var e error
		out, e = q.ListUserIdentities(ctx, userID)
		return e
	})
	return out, err
}

func (r *UserRepository) GetByIdentityWithRoles(ctx context.Context, scope []uuid.UUID, provider, subject string) (userdb.UsrAppUser, []userdb.ListUserOrgAssignmentsRow, error) {
	var u userdb.UsrAppUser
	var roles []userdb.ListUserOrgAssignmentsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if u, e = q.GetAppUserByIdentity(ctx, userdb.GetAppUserByIdentityParams{
			Lower:   provider,
			Subject: subject,
		}); e != nil {
			return e
		}
		roles, e = q.ListUserOrgAssignments(ctx, u.ID)
		return e
	})
	return u, roles, err
}

func (r *UserRepository) UnlinkIdentity(ctx context.Context, scope []uuid.UUID, arg userdb.DeleteUserIdentityParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteUserIdentity(ctx, arg)
		return e
	})
	return n, err
}

func (r *UserRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, limit)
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
					return q.MarkOutboxPublished(ctx, userdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}

func (r *UserRepository) ListTableVariants(ctx context.Context, scope []uuid.UUID, actor uuid.UUID, tableKey *string) ([]userdb.UsrTableVariant, error) {
	var rows []userdb.UsrTableVariant
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListTableVariants(ctx, userdb.ListTableVariantsParams{
			OrganizationID: scope[0],
			UserRef:        actor,
			TableKey:       tableKey,
		})
		return e
	})
	return rows, err
}

func (r *UserRepository) GetTableVariant(ctx context.Context, scope []uuid.UUID, actor, id uuid.UUID) (userdb.UsrTableVariant, error) {
	var row userdb.UsrTableVariant
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		row, e = r.q.WithTx(tx).GetTableVariant(ctx, userdb.GetTableVariantParams{
			ID:             id,
			OrganizationID: scope[0],
			UserRef:        actor,
		})
		return e
	})
	return row, err
}

func (r *UserRepository) CreateTableVariant(ctx context.Context, scope []uuid.UUID, arg userdb.CreateTableVariantParams) (userdb.UsrTableVariant, error) {
	var row userdb.UsrTableVariant
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if arg.IsDefault {
			creator := arg.CreatedBy
			if e := q.ClearDefaultTableVariants(ctx, userdb.ClearDefaultTableVariantsParams{
				OrganizationID: arg.OrganizationID,
				UserRef:        arg.UserRef,
				TableKey:       arg.TableKey,
				UpdatedBy:      &creator,
			}); e != nil {
				return e
			}
		}
		var e error
		row, e = q.CreateTableVariant(ctx, arg)
		return e
	})
	return row, err
}

func (r *UserRepository) UpdateTableVariant(ctx context.Context, scope []uuid.UUID, arg userdb.UpdateTableVariantParams, tableKey string) (userdb.UsrTableVariant, error) {
	var row userdb.UsrTableVariant
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if arg.IsDefault {
			id := arg.ID
			if e := q.ClearDefaultTableVariants(ctx, userdb.ClearDefaultTableVariantsParams{
				OrganizationID: arg.OrganizationID,
				UserRef:        arg.UserRef,
				TableKey:       tableKey,
				UpdatedBy:      arg.UpdatedBy,
				ExcludeID:      &id,
			}); e != nil {
				return e
			}
		}
		var e error
		row, e = q.UpdateTableVariant(ctx, arg)
		return e
	})
	return row, err
}

func (r *UserRepository) DeleteTableVariant(ctx context.Context, scope []uuid.UUID, arg userdb.DeleteTableVariantParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteTableVariant(ctx, arg)
		return e
	})
	return n, err
}
