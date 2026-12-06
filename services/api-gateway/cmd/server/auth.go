package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/auth"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

const (
	sessionCookie = "erp_session"
	refreshCookie = "erp_refresh"
)

type authRuntime struct {
	secret   []byte
	devAuth  bool
	oidc     *auth.OIDCVerifier
	sessions *auth.SessionStore
}

type userSummary struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	FullName    string   `json:"fullName"`
	Email       string   `json:"email"`
	ActiveOrgID string   `json:"activeOrgId"`
	AdminTier   int      `json:"adminTier"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

func handleLogin(rt *authRuntime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OrgCode        string `json:"orgCode"`
			OrganizationID string `json:"organizationId"`
			Username       string `json:"username"`
			Email          string `json:"email"`
			Password       string `json:"password"`
			IDToken        string `json:"idToken"`
			AccessToken    string `json:"accessToken"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request", "")
			return
		}
		if !rt.devAuth {
			if rt.oidc == nil {
				writeErr(w, http.StatusNotImplemented, "OIDC_REQUIRED", "DEV_AUTH_MODE is disabled; configure OIDC_ISSUER_URL or OIDC_JWKS_URL", "")
				return
			}
			rawOIDC := firstNonEmptyStr(req.IDToken, req.AccessToken, strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Authorization")), "Bearer "))
			if rawOIDC == "" {
				writeErr(w, http.StatusUnauthorized, "OIDC_TOKEN_REQUIRED", "OIDC idToken/accessToken or Bearer token is required", "")
				return
			}
			oidcClaims, err := rt.oidc.Verify(r.Context(), rawOIDC, time.Now().UTC())
			if err != nil {
				writeErr(w, http.StatusUnauthorized, "OIDC_INVALID_TOKEN", "OIDC token verification failed: "+err.Error(), "")
				return
			}
			if len(oidcClaims.OrgScope) == 0 && strings.TrimSpace(oidcClaims.OrgID) != "" && strings.TrimSpace(oidcClaims.OrgID) != systemOrgID {
				oidcClaims.OrgScope = []string{strings.TrimSpace(oidcClaims.OrgID)}
			}
			isSysAdmin := slices.Contains(oidcClaims.Roles, "SYSTEM_ADMIN")
			if len(oidcClaims.OrgScope) == 0 && !isSysAdmin {
				writeErr(w, http.StatusForbidden, "ORG_SCOPE_DENIED", "OIDC token does not include any authorized organization scope", "")
				return
			}
			requestedOrgID := strings.TrimSpace(req.OrganizationID)
			if requestedOrgID == "" && strings.TrimSpace(req.OrgCode) != "" {
				requestedOrgID = resolveOrg("", req.OrgCode).ID
			}
			if requestedOrgID != "" {
				if requestedOrgID == systemOrgID || (!isSysAdmin && !slices.Contains(oidcClaims.OrgScope, requestedOrgID)) {
					writeErr(w, http.StatusForbidden, "ORG_SCOPE_DENIED", "Requested organization is outside OIDC token scope", "")
					return
				}
				oidcClaims.OrgID = requestedOrgID
			} else if strings.TrimSpace(oidcClaims.OrgID) == "" || oidcClaims.OrgID == systemOrgID {
				if len(oidcClaims.OrgScope) > 0 {
					oidcClaims.OrgID = oidcClaims.OrgScope[0]
				} else {
					oidcClaims.OrgID = defaultOrgID
				}
			}
			activeOrg := resolveOrg(oidcClaims.OrgID, "")
			if oidcClaims.JTI == "" {
				oidcClaims.JTI = uuid.NewString()
			}
			perms := oidcClaims.Permissions
			for _, p := range permissionsForRoles(oidcClaims.Roles) {
				if !slices.Contains(perms, p) {
					perms = append(perms, p)
				}
			}
			oidcClaims.Permissions = perms
			adminTier := httpx.AdminTierForRoles(oidcClaims.Roles)
			oidcClaims.AdminTier = adminTier
			now := time.Now().UTC()
			streamClaims := oidcClaims
			streamClaims.TokenUse = "stream"
			streamClaims.IssuedAt = now.Unix()
			streamClaims.ExpiresAt = now.Add(60 * time.Second).Unix()
			streamTicket, err := auth.SignHS256(streamClaims, rt.secret)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "TOKEN_SIGN_ERROR", err.Error(), "")
				return
			}
			refreshTok, rerr := rt.sessions.IssueRefreshToken(r.Context(), oidcClaims, 7*24*time.Hour)
			if rerr != nil {
				log.Printf("WARN: issue OIDC refresh token failed: %v", rerr)
			}
			setSessionCookies(w, r, rawOIDC, refreshTok, 28800)
			writeJSON(w, http.StatusOK, map[string]any{
				"token":        rawOIDC,
				"refreshToken": refreshTok,
				"streamTicket": streamTicket,
				"expiresIn":    28800,
				"user": userSummary{
					ID:          oidcClaims.Subject,
					Username:    oidcClaims.Username,
					FullName:    oidcClaims.FullName,
					Email:       oidcClaims.Email,
					ActiveOrgID: activeOrg.ID,
					AdminTier:   adminTier,
					Roles:       oidcClaims.Roles,
					Permissions: perms,
				},
				"activeOrg":     activeOrg,
				"organizations": filterOrgsForScope(oidcClaims.OrgScope, oidcClaims.Roles),
			})
			return
		}

		req.Username = firstNonEmptyStr(req.Username, req.Email)
		if req.Username == "" || strings.TrimSpace(req.Password) == "" {
			writeErr(w, http.StatusBadRequest, "VALIDATION_ERROR", "username and password are required", "")
			return
		}

		activeOrg := resolveOrg(req.OrganizationID, req.OrgCode)
		userID := defaultUID
		if req.Username != "admin.finance" && req.Username != "admin.ho" {
			userID = uuid.NewSHA1(uuid.NameSpaceOID, []byte("erp-user:"+req.Username)).String()
		}

		var (
			roles        []string
			dynamicPerms []string
			orgScope     []string
			fullName     string
			email        string
			visibleOrg   []orgSummary
		)
		if dyn, ok := func() (dynamicUserSession, bool) {
			if isDemoUsername(req.Username) {
				return dynamicUserSession{}, false
			}
			return resolveDynamicUser(r.Context(), req.Username, rt.secret, req.OrganizationID)
		}(); ok {
			userID = dyn.UserID
			if dyn.Username != "" {
				req.Username = dyn.Username
			}
			fullName = dyn.FullName
			email = dyn.Email
			roles = dyn.Roles
			dynamicPerms = dyn.Permissions
			orgScope = dyn.OrgScope
			activeOrg = dyn.ActiveOrg
			visibleOrg = dyn.Organizations
		} else {
			var defaultActiveOrg orgSummary
			roles, orgScope, defaultActiveOrg, fullName = resolveDevPersona(req.Username, activeOrg)
			if req.OrganizationID == "" && req.OrgCode == "" {
				activeOrg = defaultActiveOrg
			} else if !slices.Contains(orgScope, activeOrg.ID) {
				// Prevent a subsidiary/branch persona from selecting an org outside its hierarchy at login.
				if slices.Contains(roles, "SYSTEM_ADMIN") {
					orgScope = append([]string{activeOrg.ID}, orgScope...)
				} else {
					activeOrg = defaultActiveOrg
				}
			}
			email = req.Username
			if !strings.Contains(email, "@") {
				email += "@sinergi.example.com"
			}
			visibleOrg = filterOrgsForScope(orgScope, roles)
		}
		perms := permissionsForRoles(roles)
		for _, p := range dynamicPerms {
			if !slices.Contains(perms, p) {
				perms = append(perms, p)
			}
		}
		adminTier := httpx.AdminTierForRoles(roles)

		now := time.Now().UTC()

		accessClaims := auth.Claims{
			JTI:         uuid.NewString(),
			Subject:     userID,
			Username:    req.Username,
			FullName:    fullName,
			Email:       email,
			OrgID:       activeOrg.ID,
			OrgScope:    orgScope,
			Roles:       roles,
			Permissions: compactTokenPermissions(roles, perms),
			AdminTier:   adminTier,
			TokenUse:    "access",
			IssuedAt:    now.Unix(),
			ExpiresAt:   now.Add(8 * time.Hour).Unix(),
		}
		token, err := auth.SignHS256(accessClaims, rt.secret)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "TOKEN_SIGN_ERROR", err.Error(), "")
			return
		}

		streamClaims := accessClaims
		streamClaims.TokenUse = "stream"
		streamClaims.ExpiresAt = now.Add(60 * time.Second).Unix()
		streamTicket, err := auth.SignHS256(streamClaims, rt.secret)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "TOKEN_SIGN_ERROR", err.Error(), "")
			return
		}

		refreshTok, rerr := rt.sessions.IssueRefreshToken(r.Context(), accessClaims, 7*24*time.Hour)
		if rerr != nil {
			log.Printf("WARN: issue dev refresh token failed: %v", rerr)
		}
		setSessionCookies(w, r, token, refreshTok, 28800)

		writeJSON(w, http.StatusOK, map[string]any{
			"token":        token,
			"refreshToken": refreshTok,
			"streamTicket": streamTicket,
			"expiresIn":    28800,
			"user": userSummary{
				ID:          userID,
				Username:    req.Username,
				FullName:    fullName,
				Email:       email,
				ActiveOrgID: activeOrg.ID,
				AdminTier:   adminTier,
				Roles:       roles,
				Permissions: perms,
			},
			"activeOrg":     activeOrg,
			"organizations": visibleOrg,
		})
	}
}

func setSessionCookies(w http.ResponseWriter, r *http.Request, accessTok, refreshTok string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    accessTok,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureCookie(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	})
	if refreshTok != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     refreshCookie,
			Value:    refreshTok,
			Path:     "/api/v1/auth",
			HttpOnly: true,
			Secure:   isSecureCookie(r),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   7 * 24 * 3600,
		})
	}
}

func handleRefresh(rt *authRuntime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refreshToken"`
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
				writeErr(w, http.StatusBadRequest, "INVALID_JSON", "Malformed JSON request", "")
				return
			}
		}
		rawRefresh := strings.TrimSpace(req.RefreshToken)
		if rawRefresh == "" {
			if c, err := r.Cookie(refreshCookie); err == nil {
				rawRefresh = strings.TrimSpace(c.Value)
			}
		}
		if rawRefresh == "" {
			writeErr(w, http.StatusUnauthorized, "REFRESH_TOKEN_REQUIRED", "Refresh token is required", "")
			return
		}
		baseClaims, nextRefresh, err := rt.sessions.RotateRefreshToken(r.Context(), rawRefresh, 7*24*time.Hour)
		if err != nil {
			code := "INVALID_REFRESH_TOKEN"
			if errors.Is(err, auth.ErrRefreshTokenReused) {
				code = "REFRESH_TOKEN_REUSED"
			}
			writeErr(w, http.StatusUnauthorized, code, err.Error(), "")
			return
		}
		now := time.Now().UTC()
		accessClaims := baseClaims
		accessClaims.JTI = uuid.NewString()
		accessClaims.TokenUse = "access"
		accessClaims.Permissions = compactTokenPermissions(accessClaims.Roles, accessClaims.Permissions)
		accessClaims.IssuedAt = now.Unix()
		accessClaims.ExpiresAt = now.Add(8 * time.Hour).Unix()
		token, err := auth.SignHS256(accessClaims, rt.secret)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "TOKEN_SIGN_ERROR", err.Error(), "")
			return
		}
		streamClaims := accessClaims
		streamClaims.TokenUse = "stream"
		streamClaims.ExpiresAt = now.Add(60 * time.Second).Unix()
		streamTicket, err := auth.SignHS256(streamClaims, rt.secret)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "TOKEN_SIGN_ERROR", err.Error(), "")
			return
		}
		setSessionCookies(w, r, token, nextRefresh, 28800)
		writeJSON(w, http.StatusOK, map[string]any{
			"token":        token,
			"refreshToken": nextRefresh,
			"streamTicket": streamTicket,
			"expiresIn":    28800,
		})
	}
}

func handleLogout(rt *authRuntime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if claims, err := extractClaimsWithRuntime(r, rt, "access"); err == nil && claims.JTI != "" {
			ttl := time.Until(time.Unix(claims.ExpiresAt, 0))
			if ttl < time.Minute {
				ttl = time.Minute
			}
			if rerr := rt.sessions.RevokeJTI(r.Context(), claims.JTI, ttl); rerr != nil {
				log.Printf("WARN: revoke JTI on logout failed: %v", rerr)
			}
		}
		var rawRefresh string
		if c, err := r.Cookie(refreshCookie); err == nil {
			rawRefresh = strings.TrimSpace(c.Value)
		}
		if rawRefresh == "" && r.Body != nil {
			var req struct {
				RefreshToken string `json:"refreshToken"`
			}
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
				rawRefresh = strings.TrimSpace(req.RefreshToken)
			}
		}
		if rawRefresh != "" {
			if rerr := rt.sessions.RevokeRefreshToken(r.Context(), rawRefresh); rerr != nil {
				log.Printf("WARN: revoke refresh token on logout failed: %v", rerr)
			}
		}
		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookie,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   isSecureCookie(r),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
		http.SetCookie(w, &http.Cookie{
			Name:     refreshCookie,
			Value:    "",
			Path:     "/api/v1/auth",
			HttpOnly: true,
			Secure:   isSecureCookie(r),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

func isSecureCookie(r *http.Request) bool {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "true") {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "false") {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return true
	}
	if r != nil {
		if r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
			return true
		}
	}
	return false
}

func handleMe(rt *authRuntime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := extractClaimsWithRuntime(r, rt, "access")
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Valid Bearer token or session required", "")
			return
		}
		visibleOrgs := resolveVisibleOrgs(r.Context(), claims.OrgScope, claims.Roles, rt.secret)
		activeOrg := resolveOrg(claims.OrgID, "")
		for _, o := range visibleOrgs {
			if strings.EqualFold(o.ID, claims.OrgID) {
				activeOrg = o
				break
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"user": userSummary{
				ID:          claims.Subject,
				Username:    claims.Username,
				FullName:    claims.FullName,
				Email:       claims.Email,
				ActiveOrgID: claims.OrgID,
				AdminTier:   httpx.AdminTierForRoles(claims.Roles),
				Roles:       claims.Roles,
				Permissions: claims.Permissions,
			},
			"activeOrg":     activeOrg,
			"organizations": visibleOrgs,
		})
	}
}

func extractClaimsWithRuntime(r *http.Request, rt *authRuntime, expectedUse string) (auth.Claims, error) {
	var raw string
	if hdr := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(hdr, "Bearer ") {
		raw = strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer "))
	} else if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		raw = c.Value
	}
	if raw == "" {
		return auth.Claims{}, auth.ErrInvalidToken
	}

	now := time.Now().UTC()
	var (
		claims auth.Claims
		err    error
	)
	if !rt.devAuth && expectedUse != "stream" && rt.oidc != nil {
		claims, err = rt.oidc.Verify(r.Context(), raw, now)
		if err != nil {
			// Also allow gateway-issued HS256 access tokens produced by /auth/refresh.
			if hsClaims, hsErr := auth.VerifyHS256(raw, rt.secret, now); hsErr == nil {
				claims, err = hsClaims, nil
			}
		}
	} else {
		claims, err = auth.VerifyHS256(raw, rt.secret, now)
		if err != nil && rt.oidc != nil && expectedUse != "stream" {
			claims, err = rt.oidc.Verify(r.Context(), raw, now)
		}
	}
	if err != nil {
		return auth.Claims{}, err
	}
	if expectedUse != "" && claims.TokenUse != expectedUse {
		return auth.Claims{}, auth.ErrInvalidToken
	}
	if rt.sessions != nil && claims.JTI != "" && rt.sessions.IsRevoked(r.Context(), claims.JTI) {
		return auth.Claims{}, auth.ErrTokenRevoked
	}
	claims.Permissions = expandTokenPermissions(claims.Roles, claims.Permissions)
	return claims, nil
}
