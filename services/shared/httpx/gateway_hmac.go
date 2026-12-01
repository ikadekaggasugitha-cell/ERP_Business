package httpx

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultDevGatewaySecret = "dev-erp-jwt-secret-change-me"

// GatewaySigningSecret returns the shared HMAC secret used to sign/verify
// X-Gateway-Signature between api-gateway and downstream microservices.
func GatewaySigningSecret() []byte {
	if s := strings.TrimSpace(os.Getenv("GATEWAY_HMAC_SECRET")); s != "" {
		return []byte(s)
	}
	if s := strings.TrimSpace(os.Getenv("JWT_SECRET")); s != "" {
		return []byte(s)
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return nil
	}
	return []byte(defaultDevGatewaySecret)
}

// ComputeGatewaySignature computes HMAC-SHA256 over the canonical gateway identity headers.
func ComputeGatewaySignature(secret []byte, ts, userID, orgID, orgScope, roles, perms string, extra ...string) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(ts))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(userID))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(orgID))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(orgScope))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(roles))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(perms))
	if len(extra) > 0 && extra[0] != "" {
		_, _ = mac.Write([]byte("\n"))
		_, _ = mac.Write([]byte(extra[0]))
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// SignGatewayRequest attaches X-Gateway-Timestamp and X-Gateway-Signature to an outbound proxy request.
func SignGatewayRequest(r *http.Request, secret []byte) {
	if len(secret) == 0 {
		secret = GatewaySigningSecret()
	}
	if len(secret) == 0 {
		return
	}
	ts := strconv.FormatInt(time.Now().UTC().Unix(), 10)
	sig := ComputeGatewaySignature(
		secret,
		ts,
		strings.TrimSpace(r.Header.Get("X-User-Id")),
		strings.TrimSpace(r.Header.Get("X-Organization-Id")),
		strings.TrimSpace(r.Header.Get("X-Org-Scope")),
		strings.TrimSpace(r.Header.Get("X-Roles")),
		strings.TrimSpace(r.Header.Get("X-Permissions")),
		strings.TrimSpace(r.Header.Get("X-Admin-Tier")),
	)
	r.Header.Set("X-Gateway-Timestamp", ts)
	r.Header.Set("X-Gateway-Signature", sig)
}

func verifyGatewayHeaders(r *http.Request) bool {
	sig := strings.TrimSpace(r.Header.Get("X-Gateway-Signature"))
	tsRaw := strings.TrimSpace(r.Header.Get("X-Gateway-Timestamp"))
	if sig != "" {
		secret := GatewaySigningSecret()
		if len(secret) == 0 || tsRaw == "" {
			return false
		}
		tsUnix, err := strconv.ParseInt(tsRaw, 10, 64)
		if err != nil {
			return false
		}
		skew := time.Since(time.Unix(tsUnix, 0))
		if skew < -5*time.Minute || skew > 5*time.Minute {
			return false
		}
		expected := ComputeGatewaySignature(
			secret,
			tsRaw,
			strings.TrimSpace(r.Header.Get("X-User-Id")),
			strings.TrimSpace(r.Header.Get("X-Organization-Id")),
			strings.TrimSpace(r.Header.Get("X-Org-Scope")),
			strings.TrimSpace(r.Header.Get("X-Roles")),
			strings.TrimSpace(r.Header.Get("X-Permissions")),
			strings.TrimSpace(r.Header.Get("X-Admin-Tier")),
		)
		return hmac.Equal([]byte(sig), []byte(expected))
	}
	// When no X-Gateway-Signature is sent:
	// - In production (or when REQUIRE_GATEWAY_SIGNATURE=true), reject unsigned headers unless TRUST_INTERNAL_DEV=true.
	// - In local dev/test, allow unsigned internal headers unless TRUST_INTERNAL_DEV=false or REQUIRE_GATEWAY_SIGNATURE=true.
	if strings.EqualFold(strings.TrimSpace(os.Getenv("REQUIRE_GATEWAY_SIGNATURE")), "true") {
		return false
	}
	if v := strings.TrimSpace(os.Getenv("TRUST_INTERNAL_DEV")); v != "" {
		return strings.EqualFold(v, "true") || v == "1"
	}
	return !strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
}
