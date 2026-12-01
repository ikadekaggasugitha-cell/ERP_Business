package auth

import (
	"context"
	"testing"
	"time"
)

func TestSessionStoreGCPrunesExpiredFamilies(t *testing.T) {
	store := NewSessionStore("")
	ctx := context.Background()

	// Seed >10,000 expired refresh entries across families to trigger GC.
	past := time.Now().UTC().Add(-time.Hour)
	store.mu.Lock()
	for i := 0; i < 10005; i++ {
		fid := "fam-" + string(rune('a'+(i%26))) + "-" + time.Duration(i).String()
		h := "hash-" + time.Duration(i).String()
		store.refresh[h] = &refreshRecord{FamilyID: fid, ExpiresAt: past}
		store.families[fid] = []string{h}
	}
	store.mu.Unlock()

	if _, err := store.IssueRefreshToken(ctx, Claims{Subject: "u1"}, time.Hour); err != nil {
		t.Fatalf("IssueRefreshToken: %v", err)
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if len(store.refresh) != 1 {
		t.Fatalf("expected 1 active refresh token after GC, got %d", len(store.refresh))
	}
	if len(store.families) != 1 {
		t.Fatalf("expected 1 active family after GC (no family leak), got %d", len(store.families))
	}
}
