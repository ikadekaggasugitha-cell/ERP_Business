package httpx

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// idemBackend abstracts PostgreSQL persistence for IdemStore so multi-pod
// conflict behavior can be unit-tested without a live database.
type idemBackend interface {
	load(scopeKey, key string, ttl time.Duration) (*idemEntry, bool)
	reserve(scopeKey, key, reqHash string) (acquired bool, err error)
	save(scopeKey, key, reqHash, etag string, status int, body []byte)
	unreserve(scopeKey, key string)
}

type pgIdemBackend struct{ db *platform.DB }

func (p pgIdemBackend) load(scopeKey, key string, ttl time.Duration) (*idemEntry, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	var e idemEntry
	err := p.db.Pool.QueryRow(ctx, `
		SELECT req_hash, done, status, etag, body, created_at
		FROM public.idempotency_key
		WHERE scope_key = $1 AND idem_key = $2
	`, scopeKey, key).Scan(&e.reqHash, &e.done, &e.status, &e.etag, &e.body, &e.at)
	if err != nil {
		return nil, false
	}
	if time.Since(e.at) > ttl {
		_, _ = p.db.Pool.Exec(ctx, `DELETE FROM public.idempotency_key WHERE scope_key = $1 AND idem_key = $2`, scopeKey, key)
		return nil, false
	}
	return &e, true
}

func (p pgIdemBackend) reserve(scopeKey, key, reqHash string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	tag, err := p.db.Pool.Exec(ctx, `
		INSERT INTO public.idempotency_key (scope_key, idem_key, req_hash, done, status, etag, created_at)
		VALUES ($1, $2, $3, FALSE, 0, '', now())
		ON CONFLICT (scope_key, idem_key) DO UPDATE
		SET req_hash = EXCLUDED.req_hash, done = FALSE, status = 0, etag = '', body = NULL, created_at = now()
		WHERE public.idempotency_key.created_at < now() - interval '1 hour'
	`, scopeKey, key, reqHash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (p pgIdemBackend) save(scopeKey, key, reqHash, etag string, status int, body []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, _ = p.db.Pool.Exec(ctx, `
		INSERT INTO public.idempotency_key (scope_key, idem_key, req_hash, done, status, etag, body, created_at)
		VALUES ($1, $2, $3, TRUE, $4, $5, $6, now())
		ON CONFLICT (scope_key, idem_key) DO UPDATE
		SET req_hash = CASE WHEN EXCLUDED.req_hash <> '' THEN EXCLUDED.req_hash ELSE public.idempotency_key.req_hash END,
		    done = TRUE,
		    status = EXCLUDED.status,
		    etag = EXCLUDED.etag,
		    body = EXCLUDED.body,
		    created_at = now()
	`, scopeKey, key, reqHash, status, etag, body)
}

func (p pgIdemBackend) unreserve(scopeKey, key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, _ = p.db.Pool.Exec(ctx, `DELETE FROM public.idempotency_key WHERE scope_key = $1 AND idem_key = $2 AND done = FALSE`, scopeKey, key)
}

// IdemStore provides payload-hash-validated idempotency storage backed by PostgreSQL
// (public.idempotency_key) when a DB pool is available, with an in-process cache
// and O(1) FIFO eviction that never evicts in-flight reservations.
type IdemStore struct {
	mu      sync.Mutex
	m       map[string]*idemEntry
	order   *list.List
	db      *platform.DB
	backend idemBackend
	ttl     time.Duration
	max     int
}

type idemEntry struct {
	key     string
	done    bool
	reqHash string
	status  int
	etag    string
	body    []byte
	at      time.Time
	elem    *list.Element
}

type ReserveResult int

const (
	ReserveAcquired ReserveResult = iota
	ReserveInFlight
	ReserveCompleted
	ReserveHashMismatch
)

func NewIdemStore(dbs ...*platform.DB) *IdemStore {
	var db *platform.DB
	if len(dbs) > 0 && dbs[0] != nil {
		db = dbs[0]
	}
	return &IdemStore{m: make(map[string]*idemEntry), order: list.New(), db: db, ttl: time.Hour, max: 10000}
}

func (s *IdemStore) putLocked(k string, e *idemEntry) {
	if s.order == nil {
		s.order = list.New()
	}
	if old, ok := s.m[k]; ok && old.elem != nil {
		s.order.Remove(old.elem)
	}
	e.key = k
	e.elem = s.order.PushBack(e)
	s.m[k] = e
}

func (s *IdemStore) deleteLocked(k string, e *idemEntry) {
	if e != nil && e.elem != nil && s.order != nil {
		s.order.Remove(e.elem)
		e.elem = nil
	}
	delete(s.m, k)
}

func (s *IdemStore) activeDB() *platform.DB {
	if s.db != nil && s.db.Pool != nil {
		return s.db
	}
	if d := platform.DefaultDB(); d != nil && d.Pool != nil {
		return d
	}
	return nil
}

func (s *IdemStore) activeBackend() idemBackend {
	if s.backend != nil {
		return s.backend
	}
	if db := s.activeDB(); db != nil {
		return pgIdemBackend{db: db}
	}
	return nil
}

func (s *IdemStore) effectiveTTL() time.Duration {
	if s.ttl <= 0 {
		return time.Hour
	}
	return s.ttl
}

func HashBody(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (s *IdemStore) k(scopeKey, key string) string { return scopeKey + "|" + key }

// Replay writes a cached COMPLETED response for (scope,key) if present.
func (s *IdemStore) Replay(w http.ResponseWriter, scopeKey, key string) bool {
	return s.ReplayWithHash(w, scopeKey, key, "")
}

// ReplayWithHash replays a cached COMPLETED response if present. When reqHash is
// provided and differs from the original request hash, it writes 409 and returns true.
func (s *IdemStore) ReplayWithHash(w http.ResponseWriter, scopeKey, key, reqHash string) bool {
	if key == "" {
		return false
	}
	k := s.k(scopeKey, key)
	ttl := s.effectiveTTL()

	s.mu.Lock()
	var snap idemEntry
	ok := false
	if e, exists := s.m[k]; exists && time.Since(e.at) <= ttl {
		snap = *e
		ok = true
	}
	s.mu.Unlock()

	if !ok {
		if be := s.activeBackend(); be != nil {
			if dbEntry, dbOK := be.load(scopeKey, key, ttl); dbOK {
				snap = *dbEntry
				ok = true
				s.mu.Lock()
				s.putLocked(k, dbEntry)
				s.mu.Unlock()
			}
		}
	}
	if !ok || !snap.done || time.Since(snap.at) > ttl {
		return false
	}
	if reqHash != "" && snap.reqHash != "" && snap.reqHash != reqHash {
		cid := w.Header().Get("X-Correlation-Id")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusConflict)
		payload, _ := json.Marshal(map[string]any{
			"error": map[string]any{
				"code":          "IDEMPOTENCY_KEY_REUSED",
				"message":       "Idempotency-Key reused with different request payload",
				"correlationId": cid,
			},
		})
		_, _ = w.Write(payload)
		return true
	}
	if snap.etag != "" {
		w.Header().Set("ETag", snap.etag)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Idempotency-Replayed", "true")
	w.WriteHeader(snap.status)
	_, _ = w.Write(snap.body)
	return true
}

// Reserve marks a key in-flight. Returns false if already in-flight or completed.
func (s *IdemStore) Reserve(scopeKey, key string) bool {
	return s.ReserveWithHash(scopeKey, key, "") == ReserveAcquired
}

func classifyExisting(e *idemEntry, reqHash string) ReserveResult {
	if reqHash != "" && e.reqHash != "" && e.reqHash != reqHash {
		return ReserveHashMismatch
	}
	if e.done {
		return ReserveCompleted
	}
	return ReserveInFlight
}

// ReserveWithHash marks a key in-flight and stores its request payload hash.
// All database I/O runs outside s.mu so slow queries never block other keys,
// and DB conflict detection enforces single execution across multiple pods.
func (s *IdemStore) ReserveWithHash(scopeKey, key, reqHash string) ReserveResult {
	if key == "" {
		return ReserveAcquired
	}
	k := s.k(scopeKey, key)
	ttl := s.effectiveTTL()

	s.mu.Lock()
	if e, ok := s.m[k]; ok && time.Since(e.at) <= ttl {
		res := classifyExisting(e, reqHash)
		s.mu.Unlock()
		return res
	}
	placeholder := &idemEntry{reqHash: reqHash, at: time.Now()}
	s.evictLocked()
	s.putLocked(k, placeholder)
	s.mu.Unlock()

	be := s.activeBackend()
	if be == nil {
		return ReserveAcquired
	}

	acquired, err := be.reserve(scopeKey, key, reqHash)
	if err != nil || acquired {
		return ReserveAcquired
	}

	// Another pod already reserved or completed this key in PostgreSQL.
	if dbEntry, dbOK := be.load(scopeKey, key, ttl); dbOK {
		s.mu.Lock()
		s.putLocked(k, dbEntry)
		res := classifyExisting(dbEntry, reqHash)
		s.mu.Unlock()
		return res
	}

	s.mu.Lock()
	if cur, ok := s.m[k]; ok && cur == placeholder {
		s.deleteLocked(k, cur)
	}
	s.mu.Unlock()
	return ReserveInFlight
}

// Save records the final response and marks the key completed.
func (s *IdemStore) Save(scopeKey, key string, status int, body []byte) {
	s.SaveWithHashAndETag(scopeKey, key, "", "", status, body)
}

func (s *IdemStore) SaveWithHash(scopeKey, key, reqHash string, status int, body []byte) {
	s.SaveWithHashAndETag(scopeKey, key, reqHash, "", status, body)
}

func (s *IdemStore) SaveWithHashAndETag(scopeKey, key, reqHash, etag string, status int, body []byte) {
	if key == "" {
		return
	}
	k := s.k(scopeKey, key)

	s.mu.Lock()
	if reqHash == "" {
		if existing, ok := s.m[k]; ok {
			reqHash = existing.reqHash
		}
	}
	s.putLocked(k, &idemEntry{done: true, reqHash: reqHash, status: status, etag: etag, body: body, at: time.Now()})
	s.mu.Unlock()

	if be := s.activeBackend(); be != nil {
		be.save(scopeKey, key, reqHash, etag, status, body)
	}
}

// Unreserve drops an in-flight (not-yet-completed) reservation so a FAILED
// request can be retried. No-op once Save has marked the key done.
func (s *IdemStore) Unreserve(scopeKey, key string) {
	if key == "" {
		return
	}
	k := s.k(scopeKey, key)

	s.mu.Lock()
	if e, ok := s.m[k]; ok && !e.done {
		s.deleteLocked(k, e)
	}
	s.mu.Unlock()

	if be := s.activeBackend(); be != nil {
		be.unreserve(scopeKey, key)
	}
}

// evictLocked drops expired completed entries from the front of the FIFO list first,
// then drops the oldest completed entries until under cap so in-flight guards are never evicted.
func (s *IdemStore) evictLocked() {
	if len(s.m) < s.max || s.order == nil {
		return
	}
	ttl := s.effectiveTTL()
	now := time.Now()
	for el := s.order.Front(); el != nil; {
		next := el.Next()
		e := el.Value.(*idemEntry)
		if now.Sub(e.at) <= ttl {
			break
		}
		if e.done {
			s.deleteLocked(e.key, e)
		}
		el = next
	}
	for el := s.order.Front(); el != nil && len(s.m) >= s.max; {
		next := el.Next()
		e := el.Value.(*idemEntry)
		if e.done {
			s.deleteLocked(e.key, e)
		}
		el = next
	}
}
