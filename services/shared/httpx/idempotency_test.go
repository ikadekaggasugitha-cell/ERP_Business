package httpx

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

type fakeDBBackend struct {
	mu      sync.Mutex
	rows    map[string]idemEntry
	onResFn func(scopeKey, key string)
}

func newFakeDBBackend() *fakeDBBackend {
	return &fakeDBBackend{rows: make(map[string]idemEntry)}
}

func (f *fakeDBBackend) load(scopeKey, key string, ttl time.Duration) (*idemEntry, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.rows[scopeKey+"|"+key]
	if !ok || time.Since(e.at) > ttl {
		return nil, false
	}
	cp := e
	return &cp, true
}

func (f *fakeDBBackend) reserve(scopeKey, key, reqHash string) (bool, error) {
	if f.onResFn != nil {
		f.onResFn(scopeKey, key)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	k := scopeKey + "|" + key
	if existing, ok := f.rows[k]; ok && time.Since(existing.at) <= time.Hour {
		return false, nil
	}
	f.rows[k] = idemEntry{reqHash: reqHash, at: time.Now()}
	return true, nil
}

func (f *fakeDBBackend) save(scopeKey, key, reqHash, etag string, status int, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := scopeKey + "|" + key
	if reqHash == "" {
		if existing, ok := f.rows[k]; ok {
			reqHash = existing.reqHash
		}
	}
	f.rows[k] = idemEntry{done: true, reqHash: reqHash, status: status, etag: etag, body: append([]byte(nil), body...), at: time.Now()}
}

func (f *fakeDBBackend) unreserve(scopeKey, key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := scopeKey + "|" + key
	if e, ok := f.rows[k]; ok && !e.done {
		delete(f.rows, k)
	}
}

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

func TestIdemStoreMultiPodConflictPreventsDoubleExecution(t *testing.T) {
	sharedDB := newFakeDBBackend()
	podA := NewIdemStore()
	podA.backend = sharedDB
	podB := NewIdemStore()
	podB.backend = sharedDB

	// Pod A acquires the key first.
	if res := podA.ReserveWithHash("org1", "pay-1", "hashA"); res != ReserveAcquired {
		t.Fatalf("podA expected ReserveAcquired, got %v", res)
	}
	// Pod B tries the same key concurrently while Pod A is in-flight.
	if res := podB.ReserveWithHash("org1", "pay-1", "hashA"); res != ReserveInFlight {
		t.Fatalf("podB expected ReserveInFlight, got %v", res)
	}
	// Pod B tries with a different payload hash.
	if res := podB.ReserveWithHash("org1", "pay-1", "hashB"); res != ReserveHashMismatch {
		t.Fatalf("podB expected ReserveHashMismatch, got %v", res)
	}

	// Pod A completes and saves response.
	podA.SaveWithHashAndETag("org1", "pay-1", "hashA", `"v1"`, http.StatusCreated, []byte(`{"id":"123"}`))

	// Pod C (cold cache) sees ReserveCompleted and can replay from DB.
	podC := NewIdemStore()
	podC.backend = sharedDB
	if res := podC.ReserveWithHash("org1", "pay-1", "hashA"); res != ReserveCompleted {
		t.Fatalf("podC expected ReserveCompleted, got %v", res)
	}
	rec := httptest.NewRecorder()
	if !podC.ReplayWithHash(rec, "org1", "pay-1", "hashA") {
		t.Fatalf("podC expected ReplayWithHash to succeed")
	}
	if rec.Code != http.StatusCreated || rec.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("unexpected replay response: status=%d header=%q", rec.Code, rec.Header().Get("Idempotency-Replayed"))
	}
}

func TestIdemStoreDoesNotHoldMutexDuringDBIO(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	be := newFakeDBBackend()
	be.onResFn = func(_, key string) {
		if key == "slow-key" {
			close(entered)
			<-release
		}
	}

	store := NewIdemStore()
	store.backend = be

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = store.ReserveWithHash("org1", "slow-key", "h1")
	}()

	<-entered

	done := make(chan ReserveResult, 1)
	go func() {
		done <- store.ReserveWithHash("org1", "fast-key", "h2")
	}()

	select {
	case res := <-done:
		if res != ReserveAcquired {
			t.Fatalf("fast-key expected ReserveAcquired, got %v", res)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("fast-key was blocked by slow-key DB I/O (mutex held across DB call)")
	}

	close(release)
	wg.Wait()
}
