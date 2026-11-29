package eventbus

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDrainOutboxReturnsBeginErrorWithoutCallingClaim(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://127.0.0.1:1/erp?sslmode=disable")
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	claimed := false
	n, err := DrainOutbox(ctx, pool, nil, func(context.Context, pgx.Tx) ([]OutboxItem, error) {
		claimed = true
		return nil, nil
	})
	if n != 0 {
		t.Fatalf("published = %d, want 0", n)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if claimed {
		t.Fatal("claim should not be invoked when Begin fails")
	}
}
