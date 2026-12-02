package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
	ErrRefreshTokenReused  = errors.New("refresh token reuse detected; session family revoked")
)

type refreshRecord struct {
	Claims    Claims    `json:"claims"`
	FamilyID  string    `json:"familyId"`
	Used      bool      `json:"used"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// SessionStore manages JTI revocation, refresh token rotation, and optional
// distributed rate limiting. Uses an in-memory store by default and optionally
// syncs to Redis via lightweight stdlib RESP2 when REDIS_URL is configured.
type SessionStore struct {
	mu       sync.Mutex
	revoked  map[string]time.Time
	refresh  map[string]*refreshRecord
	families map[string][]string // familyID -> tokenHashes
	lastGC   time.Time
	redis    *redisRESPClient
}

// NewSessionStore constructs a SessionStore; redisURL may be empty for in-memory mode.
func NewSessionStore(redisURL string) *SessionStore {
	s := &SessionStore{
		revoked:  make(map[string]time.Time),
		refresh:  make(map[string]*refreshRecord),
		families: make(map[string][]string),
	}
	if strings.TrimSpace(redisURL) != "" {
		if rc, err := newRedisRESPClient(redisURL); err == nil {
			s.redis = rc
		}
	}
	return s
}

// RevokeJTI marks a token's jti as revoked until ttl elapses.
func (s *SessionStore) RevokeJTI(ctx context.Context, jti string, ttl time.Duration) error {
	jti = strings.TrimSpace(jti)
	if jti == "" {
		return nil
	}
	if ttl <= 0 {
		ttl = 8 * time.Hour
	}
	if s.redis != nil {
		if err := s.redis.setEX(ctx, "erp:revoked:"+jti, "1", ttl); err == nil {
			return nil
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked(time.Now().UTC())
	s.revoked[jti] = time.Now().UTC().Add(ttl)
	return nil
}

// IsRevoked reports whether jti is currently in the revocation denylist.
func (s *SessionStore) IsRevoked(ctx context.Context, jti string) bool {
	jti = strings.TrimSpace(jti)
	if jti == "" {
		return false
	}
	if s.redis != nil {
		if val, ok, err := s.redis.get(ctx, "erp:revoked:"+jti); err == nil {
			if ok && val != "" {
				return true
			}
			// Check local fallback cache as well in case Redis had a transient outage during revoke.
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.revoked[jti]
	if !ok {
		return false
	}
	if time.Now().UTC().After(exp) {
		delete(s.revoked, jti)
		return false
	}
	return true
}

// IssueRefreshToken creates a new opaque refresh token bound to claims.
func (s *SessionStore) IssueRefreshToken(ctx context.Context, claims Claims, ttl time.Duration) (string, error) {
	return s.issueWithFamily(ctx, claims, uuid.NewString(), ttl)
}

func (s *SessionStore) issueWithFamily(ctx context.Context, claims Claims, familyID string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	raw, err := generateOpaqueToken()
	if err != nil {
		return "", err
	}
	hash := hashToken(raw)
	rec := &refreshRecord{
		Claims:    claims,
		FamilyID:  familyID,
		Used:      false,
		ExpiresAt: time.Now().UTC().Add(ttl),
	}
	if s.redis != nil {
		if b, err := json.Marshal(rec); err == nil {
			if err := s.redis.setEX(ctx, "erp:refresh:"+hash, string(b), ttl); err == nil {
				return raw, nil
			}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked(time.Now().UTC())
	s.refresh[hash] = rec
	s.families[familyID] = append(s.families[familyID], hash)
	return raw, nil
}

// RotateRefreshToken validates rawToken, marks it used, and issues a replacement token.
// Replaying an already-consumed refresh token revokes the entire token family.
func (s *SessionStore) RotateRefreshToken(ctx context.Context, rawToken string, ttl time.Duration) (Claims, string, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return Claims{}, "", ErrInvalidRefreshToken
	}
	hash := hashToken(rawToken)
	now := time.Now().UTC()

	if s.redis != nil {
		if val, ok, err := s.redis.get(ctx, "erp:refresh:"+hash); err == nil && ok {
			var rec refreshRecord
			if json.Unmarshal([]byte(val), &rec) == nil {
				if now.After(rec.ExpiresAt) {
					if derr := s.redis.del(ctx, "erp:refresh:"+hash); derr != nil {
						log.Printf("WARN: redis delete expired refresh token failed: %v", derr)
					}
					return Claims{}, "", ErrInvalidRefreshToken
				}
				if rec.Used {
					if derr := s.redis.del(ctx, "erp:refresh:"+hash); derr != nil {
						log.Printf("WARN: redis delete replayed refresh token failed: %v", derr)
					}
					return Claims{}, "", ErrRefreshTokenReused
				}
				rec.Used = true
				if b, err := json.Marshal(&rec); err == nil {
					rem := time.Until(rec.ExpiresAt)
					if rem < time.Minute {
						rem = time.Minute
					}
					if serr := s.redis.setEX(ctx, "erp:refresh:"+hash, string(b), rem); serr != nil {
						log.Printf("WARN: redis mark refresh token used failed: %v", serr)
					}
				}
				nextToken, err := s.issueWithFamily(ctx, rec.Claims, rec.FamilyID, ttl)
				if err != nil {
					return Claims{}, "", err
				}
				return rec.Claims, nextToken, nil
			}
		}
	}

	s.mu.Lock()
	rec, ok := s.refresh[hash]
	if !ok || now.After(rec.ExpiresAt) {
		delete(s.refresh, hash)
		s.mu.Unlock()
		return Claims{}, "", ErrInvalidRefreshToken
	}
	if rec.Used {
		// Replay detected: revoke entire family.
		for _, h := range s.families[rec.FamilyID] {
			delete(s.refresh, h)
		}
		delete(s.families, rec.FamilyID)
		s.mu.Unlock()
		return Claims{}, "", ErrRefreshTokenReused
	}
	rec.Used = true
	claims := rec.Claims
	familyID := rec.FamilyID
	s.mu.Unlock()

	nextToken, err := s.issueWithFamily(ctx, claims, familyID, ttl)
	if err != nil {
		return Claims{}, "", err
	}
	return claims, nextToken, nil
}

// RevokeRefreshToken invalidates rawToken (and its in-memory family) so it cannot be refreshed after logout.
func (s *SessionStore) RevokeRefreshToken(ctx context.Context, rawToken string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil
	}
	hash := hashToken(rawToken)
	if s.redis != nil {
		if err := s.redis.del(ctx, "erp:refresh:"+hash); err != nil {
			log.Printf("WARN: redis revoke refresh token failed: %v", err)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.refresh[hash]; ok {
		for _, h := range s.families[rec.FamilyID] {
			delete(s.refresh, h)
		}
		delete(s.families, rec.FamilyID)
	}
	delete(s.refresh, hash)
	return nil
}

// AllowRateLimit performs a fixed-window distributed rate limit check in Redis when configured.
// Returns (allowed, usedRedis). When usedRedis is false, callers fall back to local token bucket.
func (s *SessionStore) AllowRateLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, bool) {
	if s.redis == nil || limit <= 0 || window <= 0 {
		return true, false
	}
	bucket := time.Now().UTC().Unix() / int64(window.Seconds())
	rKey := fmt.Sprintf("erp:rl:%s:%d", key, bucket)
	count, err := s.redis.incrWithExpire(ctx, rKey, window)
	if err != nil {
		return true, false
	}
	return count <= int64(limit), true
}

func (s *SessionStore) gcLocked(now time.Time) {
	if len(s.revoked) <= 10000 && len(s.refresh) <= 10000 && len(s.families) <= 10000 {
		return
	}
	if !s.lastGC.IsZero() && now.Sub(s.lastGC) < time.Minute {
		return
	}
	s.lastGC = now
	for k, exp := range s.revoked {
		if now.After(exp) {
			delete(s.revoked, k)
		}
	}
	for k, rec := range s.refresh {
		if now.After(rec.ExpiresAt) {
			delete(s.refresh, k)
		}
	}
	for fid, hashes := range s.families {
		kept := hashes[:0]
		for _, h := range hashes {
			if _, ok := s.refresh[h]; ok {
				kept = append(kept, h)
			}
		}
		if len(kept) == 0 {
			delete(s.families, fid)
		} else {
			s.families[fid] = kept
		}
	}
}

func generateOpaqueToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
