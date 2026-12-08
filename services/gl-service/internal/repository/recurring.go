package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
)

func (r *JournalRepository) CreateRecurringTemplate(
	ctx context.Context,
	scope []uuid.UUID,
	in gldb.CreateRecurringTemplateParams,
) (gldb.CreateRecurringTemplateRow, error) {
	var out gldb.CreateRecurringTemplateRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := gldb.New(tx).CreateRecurringTemplate(ctx, in)
		if e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, err
}

func (r *JournalRepository) ListRecurringTemplates(
	ctx context.Context,
	scope []uuid.UUID,
	limit, offset int32,
) ([]gldb.ListRecurringTemplatesRow, int64, error) {
	var items []gldb.ListRecurringTemplatesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		cnt, e := q.CountRecurringTemplates(ctx)
		if e != nil {
			return e
		}
		rows, e := q.ListRecurringTemplates(ctx, gldb.ListRecurringTemplatesParams{
			Limit:  limit,
			Offset: offset,
		})
		if e != nil {
			return e
		}
		items = rows
		total = cnt
		return nil
	})
	return items, total, err
}
