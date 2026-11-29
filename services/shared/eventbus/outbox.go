package eventbus

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxItem pairs a domain event envelope with a callback that marks its row
// published inside the same database transaction.
type OutboxItem struct {
	Envelope Envelope
	Mark     func(context.Context) error
}

// DrainOutbox claims a batch of unpublished outbox rows inside a single
// transaction, publishes each envelope, marks it published, and commits any
// already-published rows even if a later publish fails.
func DrainOutbox(
	ctx context.Context,
	pool *pgxpool.Pool,
	pub *Publisher,
	claim func(context.Context, pgx.Tx) ([]OutboxItem, error),
) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	items, err := claim(ctx, tx)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}

	published := 0
	var pubErr error
	for _, item := range items {
		if err := pub.Publish(ctx, item.Envelope); err != nil {
			pubErr = err
			break
		}
		if err := item.Mark(ctx); err != nil {
			pubErr = err
			break
		}
		published++
	}
	if published > 0 {
		if err := tx.Commit(ctx); err != nil {
			return 0, err
		}
	}
	return published, pubErr
}
