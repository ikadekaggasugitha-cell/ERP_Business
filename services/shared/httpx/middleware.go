package httpx

import (
	"context"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/shared/telemetry"
)

type ctxKey int

const (
	correlationKey ctxKey = iota
	scopeKey
	userKey
	rolesKey
	permsKey
	adminTierKey
)

// ---- context accessors -----------------------------------------------------

func Correlation(ctx context.Context) string {
	if v, ok := ctx.Value(correlationKey).(string); ok {
		return v
	}
	return ""
}

func Scope(ctx context.Context) []uuid.UUID {
	if v, ok := ctx.Value(scopeKey).([]uuid.UUID); ok {
		return v
	}
	return nil
}

func User(ctx context.Context) uuid.UUID {
	if v, ok := ctx.Value(userKey).(uuid.UUID); ok {
		return v
	}
	return uuid.Nil
}

func Roles(ctx context.Context) []string {
	if v, ok := ctx.Value(rolesKey).([]string); ok {
		return v
	}
	return nil
}

func Permissions(ctx context.Context) []string {
	if v, ok := ctx.Value(permsKey).([]string); ok {
		return v
	}
	return nil
}

func HasRole(ctx context.Context, role string) bool {
	return slices.Contains(Roles(ctx), role)
}

func HasPermission(ctx context.Context, perm string) bool {
	perms := Permissions(ctx)
	alt := perm
	if strings.Contains(perm, ":") {
		alt = strings.ReplaceAll(perm, ":", ".")
	} else if strings.Contains(perm, ".") {
		alt = strings.ReplaceAll(perm, ".", ":")
	}
	return slices.Contains(perms, perm) ||
		slices.Contains(perms, alt) ||
		slices.Contains(perms, "*") ||
		slices.Contains(perms, "*:*") ||
		slices.Contains(perms, "*.*")
}

// ---- middleware ------------------------------------------------------------

// Middleware injects correlation id, W3C traceparent context, org scope, acting user,
// roles, admin tier, and permissions into the request context, echoes X-Correlation-Id
// and traceparent, exports OTLP spans when configured, and recovers panics.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cid := strings.TrimSpace(r.Header.Get("X-Correlation-Id"))
		if cid == "" {
			cid = uuid.NewString()
		}
		w.Header().Set("X-Correlation-Id", cid)

		parentTC, childTC := telemetry.ExtractOrGenerate(r.Header)
		w.Header().Set(telemetry.HeaderTraceparent, childTC.String())
		if childTC.TraceState != "" {
			w.Header().Set(telemetry.HeaderTracestate, childTC.TraceState)
		}

		ctx := context.WithValue(r.Context(), correlationKey, cid)
		if !strings.Contains(r.URL.Path, "/stream") {
			timeoutSec := 30
			if rawTO := strings.TrimSpace(os.Getenv("HTTP_REQUEST_TIMEOUT_SECONDS")); rawTO != "" {
				if parsed, err := strconv.Atoi(rawTO); err == nil && parsed > 0 {
					timeoutSec = parsed
				}
			}
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
			defer cancel()
		}
		ctx = telemetry.WithTraceContext(ctx, childTC)
		ctx, span := telemetry.StartSpan(ctx, r.Method+" "+r.URL.Path, 2, parentTC.SpanID)
		if span != nil {
			span.SetAttribute("http.method", r.Method)
			span.SetAttribute("http.target", r.URL.Path)
			span.SetAttribute("correlation.id", cid)
			defer span.End()
		}

		if verifyGatewayHeaders(r) {
			scope := mergeScopes(parseScope(r.Header.Get("X-Organization-Id")), parseScope(r.Header.Get("X-Org-Scope")))
			ctx = context.WithValue(ctx, scopeKey, scope)
			if u, err := uuid.Parse(strings.TrimSpace(r.Header.Get("X-User-Id"))); err == nil {
				ctx = context.WithValue(ctx, userKey, u)
			}
			roles := parseCSV(r.Header.Get("X-Roles"))
			if len(roles) > 0 {
				ctx = context.WithValue(ctx, rolesKey, roles)
			}
			if perms := parseCSV(r.Header.Get("X-Permissions")); len(perms) > 0 {
				ctx = context.WithValue(ctx, permsKey, perms)
			}
			tier := AdminTierForRoles(roles)
			if rawTier := strings.TrimSpace(r.Header.Get("X-Admin-Tier")); rawTier != "" {
				if parsed, err := strconv.Atoi(rawTier); err == nil && parsed >= AdminTierSystem && parsed <= AdminTierNone {
					// Never let X-Admin-Tier elevate above what Roles allow when Roles are present.
					if len(roles) == 0 || parsed >= tier {
						tier = parsed
					}
				}
			}
			ctx = context.WithValue(ctx, adminTierKey, tier)
		}
		rWithCtx := r.WithContext(ctx)
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		defer func() {
			if rec := recover(); rec != nil {
				if span != nil {
					span.SetStatus(telemetry.StatusError, "panic")
				}
				log.Printf("[panic] cid=%s traceId=%s panic=%v", cid, childTC.TraceID, rec)
				WriteError(sw, rWithCtx, Internal("panic"))
			} else {
				if span != nil {
					span.SetAttribute("http.status_code", strconv.Itoa(sw.status))
					if sw.status >= 500 {
						span.SetStatus(telemetry.StatusError, http.StatusText(sw.status))
					} else {
						span.SetStatus(telemetry.StatusOK, "")
					}
				}
				if strings.EqualFold(strings.TrimSpace(os.Getenv("HTTP_ACCESS_LOG")), "true") {
					log.Printf("[http] method=%s path=%s status=%d durMs=%d cid=%s traceId=%s",
						r.Method, r.URL.Path, sw.status, time.Since(start).Milliseconds(), cid, childTC.TraceID)
				}
			}
		}()
		next.ServeHTTP(sw, rWithCtx)
	})
}

func parseScope(h string) []uuid.UUID {
	if strings.TrimSpace(h) == "" {
		return nil
	}
	var out []uuid.UUID
	for _, p := range strings.Split(h, ",") {
		if u, err := uuid.Parse(strings.TrimSpace(p)); err == nil && !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	return out
}

func mergeScopes(primary, secondary []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(primary)+len(secondary))
	for _, u := range primary {
		if !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	for _, u := range secondary {
		if !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	return out
}

func parseCSV(h string) []string {
	if strings.TrimSpace(h) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(h, ",") {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// ---- scope & RBAC guards ---------------------------------------------------

// RequireScope returns the caller scope or a 401 if absent (deny-by-default).
// For mutating HTTP methods (POST, PUT, PATCH, DELETE), it rejects requests where
// the active organization is SystemOrgID (00000000-0000-0000-0000-000000000000) with 403
// and strips SystemOrgID from the returned scope slice.
func RequireScope(r *http.Request) ([]uuid.UUID, error) {
	s := Scope(r.Context())
	if len(s) == 0 {
		return nil, Unauthorized("X-Organization-Id (scope) wajib")
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
		if s[0] == platform.SystemOrgID {
			return nil, Forbidden("system organization (00000000-0000-0000-0000-000000000000) is read-only and cannot be selected as active tenant")
		}
		s = platform.TenantOnlyScope(s)
		if len(s) == 0 {
			return nil, Forbidden("active tenant organization scope is required for mutations")
		}
	}
	return s, nil
}

// RequireTenantOrg returns the active tenant organization and tenant-only scope, rejecting SystemOrgID.
func RequireTenantOrg(r *http.Request) (uuid.UUID, []uuid.UUID, error) {
	s := Scope(r.Context())
	if len(s) == 0 {
		return uuid.Nil, nil, Unauthorized("X-Organization-Id (scope) wajib")
	}
	if s[0] == platform.SystemOrgID {
		return uuid.Nil, nil, Forbidden("system organization (00000000-0000-0000-0000-000000000000) is read-only")
	}
	ts := platform.TenantOnlyScope(s)
	if len(ts) == 0 {
		return uuid.Nil, nil, Forbidden("active tenant organization required")
	}
	return ts[0], ts, nil
}

// RequireUser returns the acting user or a 401 if absent.
func RequireUser(r *http.Request) (uuid.UUID, error) {
	u := User(r.Context())
	if u == uuid.Nil {
		return uuid.Nil, Unauthorized("X-User-Id wajib")
	}
	return u, nil
}

// EnforceRBAC reports whether REQUIRE_RBAC is enabled (or APP_ENV=production by default unless REQUIRE_RBAC=false),
// forcing RequirePermission to reject requests missing gateway role/permission headers.
func EnforceRBAC() bool {
	v := strings.TrimSpace(os.Getenv("REQUIRE_RBAC"))
	if strings.EqualFold(v, "true") || v == "1" {
		return true
	}
	if strings.EqualFold(v, "false") || v == "0" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
}

// RequirePermission checks RBAC permission when X-Permissions or X-Roles are injected
// by the API gateway. Direct internal dev calls without gateway role headers stay allowed
// unless EnforceRBAC is explicitly enabled via REQUIRE_RBAC=true.
func RequirePermission(r *http.Request, perm string) error {
	ctx := r.Context()
	if len(Roles(ctx)) == 0 && len(Permissions(ctx)) == 0 {
		if EnforceRBAC() {
			return Forbidden("missing required permission: " + perm)
		}
		return nil
	}
	if !HasPermission(ctx, perm) {
		return Forbidden("missing required permission: " + perm)
	}
	return nil
}
