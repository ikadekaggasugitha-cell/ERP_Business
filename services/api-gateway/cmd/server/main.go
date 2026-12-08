package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/auth"
	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/proxy"
	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/sse"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/telemetry"
)

const (
	systemOrgID  = "00000000-0000-0000-0000-000000000000"
	defaultOrgID = "11111111-1111-1111-1111-111111111111" // HLD-01 (Head Office / Holding)
	branchOrgID  = "22222222-2222-2222-2222-222222222222" // SUB-PRO (Subsidiary 1)
	subLogOrgID  = "33333333-3333-3333-3333-333333333333" // SUB-LOG (Subsidiary 2)
	brcJktOrgID  = "44444444-4444-4444-4444-444444444444" // BRC-JKT (Branch under SUB-PRO)
	defaultUID   = "00000000-0000-0000-0000-000000000101"
)

func validateProductionConfig(appEnv, jwtSecret string, devAuthMode, allowAnon bool) error {
	if !strings.EqualFold(strings.TrimSpace(appEnv), "production") {
		return nil
	}
	s := strings.TrimSpace(jwtSecret)
	if s == "" || s == "dev-erp-jwt-secret-change-in-prod" || s == "dev-erp-jwt-secret-change-me" || len(s) < 32 {
		return errors.New("JWT_SECRET must be set to a strong >=32-byte secret when APP_ENV=production")
	}
	if devAuthMode {
		return errors.New("DEV_AUTH_MODE must be false when APP_ENV=production")
	}
	if allowAnon {
		return errors.New("DEV_AUTH_ALLOW_ANON must be false when APP_ENV=production")
	}
	return nil
}

func main() {
	addr := getenv("HTTP_ADDR", ":8000")
	appEnv := getenv("APP_ENV", "development")
	secretStr := getenv("JWT_SECRET", "dev-erp-jwt-secret-change-in-prod")
	if secretStr == "dev-erp-jwt-secret-change-in-prod" || secretStr == "dev-erp-jwt-secret-change-me" {
		log.Println("WARN: using default dev JWT_SECRET; set JWT_SECRET in environment")
	}
	jwtSecret := []byte(secretStr)
	devAuthMode := strings.EqualFold(getenv("DEV_AUTH_MODE", "true"), "true")
	allowAnon := strings.EqualFold(getenv("DEV_AUTH_ALLOW_ANON", "false"), "true")
	if err := validateProductionConfig(appEnv, secretStr, devAuthMode, allowAnon); err != nil {
		log.Fatalf("gateway production config check failed: %v", err)
	}
	brokers := splitCSV(os.Getenv("KAFKA_BROKERS"))
	allowedOrigins := splitCSV(getenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000,http://localhost:5173"))
	defaultAllowExt := "true"
	if strings.EqualFold(appEnv, "production") {
		defaultAllowExt = "false"
	}
	allowChromeExt := strings.EqualFold(getenv("CORS_ALLOW_CHROME_EXTENSIONS", defaultAllowExt), "true")
	allowedExtIDs := splitCSV(os.Getenv("CORS_ALLOWED_EXTENSION_IDS"))

	router, err := proxy.NewRouter()
	if err != nil {
		log.Fatalf("gateway router: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := sse.NewHub()
	go hub.StartKafkaBridge(ctx, brokers, getenv("KAFKA_GROUP_ID", "api-gateway-sse"))

	tracer := telemetry.InitFromEnv("api-gateway")
	sessions := auth.NewSessionStore(os.Getenv("REDIS_URL"))
	var oidcVerifier *auth.OIDCVerifier
	if issuer := strings.TrimSpace(os.Getenv("OIDC_ISSUER_URL")); issuer != "" || strings.TrimSpace(os.Getenv("OIDC_JWKS_URL")) != "" {
		v, err := auth.NewOIDCVerifier(auth.OIDCConfig{
			IssuerURL: issuer,
			Audience:  os.Getenv("OIDC_AUDIENCE"),
			JWKSURL:   os.Getenv("OIDC_JWKS_URL"),
		})
		if err != nil {
			log.Fatalf("oidc verifier init failed: %v", err)
		}
		oidcVerifier = v
	}

	metrics := httpx.NewMetrics("api-gateway")
	mux := newGatewayMux(router, hub, jwtSecret, devAuthMode, allowAnon, brokers, metrics, oidcVerifier, sessions)
	rps := 200
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv("RATE_LIMIT_RPS"))); err == nil && v > 0 {
		rps = v
	}
	handler := withRecovery(metrics.Wrap(withCORS(allowedOrigins, allowChromeExt, allowedExtIDs)(withRateLimit(rps, rps*2, sessions)(mux))))
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      0, // SSE connections are long-lived; REST routes set per-request write deadlines
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("api-gateway listening on %s (devAuth=%v, oidc=%v, kafka=%v)", addr, devAuthMode, oidcVerifier != nil, brokers)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	cancel()
	sc, scCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer scCancel()
	_ = srv.Shutdown(sc)
	_ = tracer.Shutdown(sc)
	log.Println("api-gateway stopped")
}

func newGatewayMux(router *proxy.Router, hub *sse.Hub, jwtSecret []byte, devAuthMode, allowAnon bool, extra ...any) *http.ServeMux {
	var brokers []string
	var metrics *httpx.Metrics
	var oidcVerifier *auth.OIDCVerifier
	var sessions *auth.SessionStore
	for _, item := range extra {
		switch v := item.(type) {
		case []string:
			brokers = v
		case *httpx.Metrics:
			metrics = v
		case *auth.OIDCVerifier:
			oidcVerifier = v
		case *auth.SessionStore:
			sessions = v
		}
	}
	if metrics == nil {
		metrics = httpx.NewMetrics("api-gateway")
	}
	if sessions == nil {
		sessions = auth.NewSessionStore("")
	}
	rt := &authRuntime{
		secret:   jwtSecret,
		devAuth:  devAuthMode,
		oidc:     oidcVerifier,
		sessions: sessions,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "api-gateway"})
	})
	mux.HandleFunc("GET /readyz", httpx.ReadinessHandler("api-gateway", func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	}))
	mux.HandleFunc("GET /metrics", metrics.Handler())
	mux.HandleFunc("GET /openapi.yaml", handleOpenAPISpec())

	mux.HandleFunc("POST /api/v1/auth/login", handleLogin(rt))
	mux.HandleFunc("POST /api/v1/auth/refresh", handleRefresh(rt))
	mux.HandleFunc("POST /api/v1/auth/logout", handleLogout(rt))
	mux.HandleFunc("GET /api/v1/auth/me", handleMe(rt))
	mux.HandleFunc("POST /api/v1/auth/stream-ticket", handleStreamTicket(rt))
	mux.HandleFunc("GET /api/v1/stream/events", handleSSE(hub, rt, allowAnon))
	mux.HandleFunc("GET /api/v1/document-flow", handleDocumentFlow(router, rt, jwtSecret, allowAnon))

	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30 * time.Second))
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10 MiB gateway payload cap
		}
		_, childTC := telemetry.ExtractOrGenerate(r.Header)
		r.Header.Set(telemetry.HeaderTraceparent, childTC.String())
		w.Header().Set(telemetry.HeaderTraceparent, childTC.String())

		rp, ok := router.Match(r.URL.Path)
		if !ok {
			writeErr(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "No upstream service configured for path", r.Header.Get("X-Correlation-Id"))
			return
		}

		if !authorizeAndSignGatewayRequest(w, r, rt, jwtSecret, allowAnon) {
			return
		}
		rp.ServeHTTP(w, r)
	})
	return mux
}

// authorizeAndSignGatewayRequest strips untrusted headers, validates JWT/session/anon auth
// and organization scope, injects trusted identity headers, and signs the downstream request.
func authorizeAndSignGatewayRequest(w http.ResponseWriter, r *http.Request, rt *authRuntime, jwtSecret []byte, allowAnon bool) bool {
	r.Header.Del("X-User-Id")
	r.Header.Del("X-Roles")
	r.Header.Del("X-Permissions")
	r.Header.Del("X-Org-Scope")
	r.Header.Del("X-Admin-Tier")
	r.Header.Del("X-Gateway-Signature")
	r.Header.Del("X-Gateway-Timestamp")

	corrID := strings.TrimSpace(r.Header.Get("X-Correlation-Id"))
	if _, err := uuid.Parse(corrID); err != nil {
		corrID = uuid.NewString()
		r.Header.Set("X-Correlation-Id", corrID)
	}

	isReadMethod := r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions

	claims, err := extractClaimsWithRuntime(r, rt, "access")
	if err != nil {
		if !allowAnon {
			writeErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Valid Bearer token or session required", corrID)
			return false
		}
		orgID := validUUIDOrDefault(r.Header.Get("X-Organization-Id"), defaultOrgID)
		if orgID == systemOrgID {
			orgID = defaultOrgID
		}
		scope := orgID
		r.Header.Set("X-Organization-Id", scope)
		r.Header.Set("X-Org-Scope", scope)
		r.Header.Set("X-User-Id", defaultUID)
		r.Header.Set("X-Roles", "TENANT_USER")
		r.Header.Set("X-Admin-Tier", strconv.Itoa(httpx.AdminTierNone))
		r.Header.Set("X-Permissions", strings.Join(permissionsForRoles([]string{"TENANT_USER"}), ","))
		httpx.SignGatewayRequest(r, gatewayHMACSecret(jwtSecret))
		return true
	}

	if !isReadMethod && isDemoViewerRoles(claims.Roles) {
		writeErr(w, http.StatusForbidden, "DEMO_READ_ONLY", "Akun demo hanya memiliki akses lihat (read-only). Aksi tambah, ubah, dan hapus dinonaktifkan.", corrID)
		return false
	}

	requestedOrg := strings.TrimSpace(r.Header.Get("X-Organization-Id"))
	if requestedOrg == "" {
		requestedOrg = claims.OrgID
	}
	if _, err := uuid.Parse(requestedOrg); err != nil {
		writeErr(w, http.StatusBadRequest, "INVALID_ORG_ID", "X-Organization-Id must be a valid UUID", corrID)
		return false
	}
	if requestedOrg == systemOrgID {
		writeErr(w, http.StatusForbidden, "ORG_SCOPE_DENIED", "System organization cannot be selected as active tenant", corrID)
		return false
	}
	if !slices.Contains(claims.OrgScope, requestedOrg) && !slices.Contains(claims.Roles, "SYSTEM_ADMIN") {
		writeErr(w, http.StatusForbidden, "ORG_SCOPE_DENIED", "Requested organization is outside caller scope", corrID)
		return false
	}

	scopeList := []string{requestedOrg}
	for _, id := range claims.OrgScope {
		if id != requestedOrg && id != systemOrgID {
			scopeList = append(scopeList, id)
		}
	}
	if isReadMethod && !slices.Contains(scopeList, systemOrgID) {
		scopeList = append(scopeList, systemOrgID)
	}

	effectivePerms := slices.Clone(claims.Permissions)
	for _, rpPerm := range permissionsForRoles(claims.Roles) {
		if !slices.Contains(effectivePerms, rpPerm) {
			effectivePerms = append(effectivePerms, rpPerm)
		}
	}

	adminTier := httpx.AdminTierForRoles(claims.Roles)
	r.Header.Set("X-Organization-Id", strings.Join(scopeList, ","))
	r.Header.Set("X-Org-Scope", strings.Join(scopeList, ","))
	r.Header.Set("X-User-Id", claims.Subject)
	r.Header.Set("X-Roles", strings.Join(claims.Roles, ","))
	r.Header.Set("X-Admin-Tier", strconv.Itoa(adminTier))
	r.Header.Set("X-Permissions", strings.Join(effectivePerms, ","))
	httpx.SignGatewayRequest(r, gatewayHMACSecret(jwtSecret))
	return true
}
