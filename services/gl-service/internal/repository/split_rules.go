package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
)

func (r *JournalRepository) ListDocumentSplitRules(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]gldb.ListDocumentSplitRulesRow, int64, error) {
	var rows []gldb.ListDocumentSplitRulesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		var err error
		rows, err = q.ListDocumentSplitRules(ctx, gldb.ListDocumentSplitRulesParams{Limit: limit, Offset: offset})
		if err != nil {
			return err
		}
		total, err = q.CountDocumentSplitRules(ctx)
		return err
	})
	return rows, total, err
}

func (r *JournalRepository) GetDocumentSplitRule(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (gldb.GetDocumentSplitRuleRow, error) {
	var out gldb.GetDocumentSplitRuleRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = gldb.New(tx).GetDocumentSplitRule(ctx, id)
		return err
	})
	return out, err
}

func (r *JournalRepository) CreateDocumentSplitRule(ctx context.Context, scope []uuid.UUID, in gldb.CreateDocumentSplitRuleParams) (gldb.CreateDocumentSplitRuleRow, error) {
	var out gldb.CreateDocumentSplitRuleRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = gldb.New(tx).CreateDocumentSplitRule(ctx, in)
		return err
	})
	return out, err
}

func (r *JournalRepository) UpdateDocumentSplitRule(ctx context.Context, scope []uuid.UUID, in gldb.UpdateDocumentSplitRuleParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		n, err = gldb.New(tx).UpdateDocumentSplitRule(ctx, in)
		return err
	})
	return n, err
}

func (r *JournalRepository) SoftDeleteDocumentSplitRule(ctx context.Context, scope []uuid.UUID, in gldb.SoftDeleteDocumentSplitRuleParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		n, err = gldb.New(tx).SoftDeleteDocumentSplitRule(ctx, in)
		return err
	})
	return n, err
}
