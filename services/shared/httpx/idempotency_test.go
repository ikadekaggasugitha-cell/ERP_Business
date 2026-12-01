package httpx

import (
	"strconv"
	"testing"
)

func TestIdemStoreFIFOEvictionPreservesInFlight(t *testing.T) {
	store := NewIdemStore()
	store.max = 3

	// Keep one in-flight reservation and two completed entries.
	if res := store.ReserveWithHash("org1", "inflight", "h0"); res != ReserveAcquired {
		t.Fatalf("expected ReserveAcquired for inflight, got %v", res)
	}
	for i := 1; i <= 2; i++ {
		k := "done-" + strconv.Itoa(i)
		if res := store.ReserveWithHash("org1", k, "h"+strconv.Itoa(i)); res != ReserveAcquired {
			t.Fatalf("expected ReserveAcquired for %s, got %v", k, res)
		}
		store.SaveWithHash("org1", k, "h"+strconv.Itoa(i), 201, []byte(`{"ok":true}`))
	}

	// Adding a 4th key must evict the oldest completed key ("done-1"), NOT "inflight".
	if res := store.ReserveWithHash("org1", "new-key", "h3"); res != ReserveAcquired {
		t.Fatalf("expected ReserveAcquired for new-key, got %v", res)
	}

	if res := store.ReserveWithHash("org1", "inflight", "h0"); res != ReserveInFlight {
		t.Fatalf("expected inflight to remain ReserveInFlight, got %v", res)
	}
	if res := store.ReserveWithHash("org1", "done-1", "h1"); res != ReserveAcquired {
		t.Fatalf("expected oldest completed key done-1 to be evicted, got %v", res)
	}
}
