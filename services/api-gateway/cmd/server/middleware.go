package main

import (
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/auth"
)

func toStringSet(items []string) map[string]struct{} {
	if len(items) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(items))
	for _, s := range items {
		set[s] = struct{}{}
	}
	return set
}

func isAllowedChromeExtensionOrigin(origin string, allowAll bool, allowedExtIDs []string) bool {
	return isAllowedChromeExtensionOriginSet(origin, allowAll, toStringSet(allowedExtIDs))
}

func isAllowedChromeExtensionOriginSet(origin string, allowAll bool, allowedExtSet map[string]struct{}) bool {
	if !strings.HasPrefix(origin, "chrome-extension://") {
		return false
	}
	extID := strings.TrimSpace(strings.TrimPrefix(origin, "chrome-extension://"))
	extID = strings.TrimSuffix(extID, "/")
	if len(allowedExtSet) > 0 {
		_, ok := allowedExtSet[extID]
		return ok
	}
	return allowAll && extID != ""
}

func withCORS(allowedOrigins []string, allowChromeExt bool, extraExtIDs ...[]string) func(http.Handler) http.Handler {
	originSet := toStringSet(allowedOrigins)
	var allowedExtSet map[string]struct{}
	if len(extraExtIDs) > 0 {
		allowedExtSet = toStringSet(extraExtIDs[0])
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				_, originAllowed := originSet[origin]
				allowed := originAllowed ||
					isAllowedChromeExtensionOriginSet(origin, allowChromeExt, allowedExtSet)
				if allowed {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Vary", "Origin")
					w.Header().Set("Access-Control-Allow-Credentials", "true")
					w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organization-Id, X-Correlation-Id, Idempotency-Key, If-Match")
					w.Header().Set("Access-Control-Expose-Headers", "ETag, X-Correlation-Id")
				}
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				cid := strings.TrimSpace(r.Header.Get("X-Correlation-Id"))
				log.Printf("[gateway-panic] cid=%s panic=%v", cid, rec)
				writeErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", cid)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type rateBucket struct {
	tokens float64
	last   time.Time
}

func withRateLimit(rps, burst int, extra ...*auth.SessionStore) func(http.Handler) http.Handler {
	var sessions *auth.SessionStore
	if len(extra) > 0 {
		sessions = extra[0]
	}
	if rps <= 0 {
		rps = 200
	}
	if burst < rps {
		burst = rps * 2
	}
	var (
		mu        sync.Mutex
		buckets   = make(map[string]*rateBucket)
		lastSweep time.Time
	)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || r.URL.Path == "/metrics" {
				next.ServeHTTP(w, r)
				return
			}
			clientIP := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
			if idx := strings.IndexByte(clientIP, ','); idx > 0 {
				clientIP = strings.TrimSpace(clientIP[:idx])
			}
			if clientIP == "" {
				host, _, err := net.SplitHostPort(r.RemoteAddr)
				if err == nil && host != "" {
					clientIP = host
				} else {
					clientIP = r.RemoteAddr
				}
			}
			if sessions != nil {
				if allowed, usedRedis := sessions.AllowRateLimit(r.Context(), clientIP, burst, time.Second); usedRedis {
					if !allowed {
						w.Header().Set("Retry-After", "1")
						writeErr(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests; please retry shortly", r.Header.Get("X-Correlation-Id"))
						return
					}
					next.ServeHTTP(w, r)
					return
				}
			}
			now := time.Now()
			mu.Lock()
			if len(buckets) > 10000 && (lastSweep.IsZero() || now.Sub(lastSweep) >= 30*time.Second) {
				lastSweep = now
				for k, b := range buckets {
					if now.Sub(b.last) > 2*time.Minute {
						delete(buckets, k)
					}
				}
				if len(buckets) > 20000 {
					for k := range buckets {
						delete(buckets, k)
						if len(buckets) <= 10000 {
							break
						}
					}
				}
			}
			b, ok := buckets[clientIP]
			if !ok {
				b = &rateBucket{tokens: float64(burst), last: now}
				buckets[clientIP] = b
			} else {
				elapsed := now.Sub(b.last).Seconds()
				b.tokens += elapsed * float64(rps)
				if b.tokens > float64(burst) {
					b.tokens = float64(burst)
				}
				b.last = now
			}
			allowed := false
			if b.tokens >= 1.0 {
				b.tokens -= 1.0
				allowed = true
			}
			mu.Unlock()
			if !allowed {
				w.Header().Set("Retry-After", "1")
				writeErr(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests; please retry shortly", r.Header.Get("X-Correlation-Id"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
