package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/auth"
	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/sse"
)

func handleStreamTicket(rt *authRuntime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := extractClaimsWithRuntime(r, rt, "access")
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Valid Bearer token or session required", "")
			return
		}
		now := time.Now().UTC()
		ticketClaims := claims
		ticketClaims.TokenUse = "stream"
		ticketClaims.IssuedAt = now.Unix()
		ticketClaims.ExpiresAt = now.Add(60 * time.Second).Unix()
		ticket, err := auth.SignHS256(ticketClaims, rt.secret)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "TOKEN_SIGN_ERROR", err.Error(), "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ticket":    ticket,
			"expiresIn": 60,
		})
	}
}

func handleSSE(hub *sse.Hub, rt *authRuntime, allowAnon bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			writeErr(w, http.StatusInternalServerError, "SSE_UNSUPPORTED", "Streaming unsupported", "")
			return
		}

		var orgID string
		var claims auth.Claims
		var err error

		if ticket := strings.TrimSpace(r.URL.Query().Get("ticket")); ticket != "" {
			claims, err = auth.VerifyHS256(ticket, rt.secret, time.Now().UTC())
			if err == nil && claims.TokenUse != "stream" {
				err = auth.ErrInvalidToken
			}
			if err == nil && rt.sessions != nil && claims.JTI != "" && rt.sessions.IsRevoked(r.Context(), claims.JTI) {
				err = auth.ErrInvalidToken
			}
		} else {
			claims, err = extractClaimsWithRuntime(r, rt, "access")
		}

		if err != nil {
			if !allowAnon {
				writeErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Valid stream ticket, Bearer token, or session required", "")
				return
			}
			orgID = validUUIDOrDefault(r.URL.Query().Get("orgId"), defaultOrgID)
			if orgID == systemOrgID {
				orgID = defaultOrgID
			}
		} else {
			orgID = strings.TrimSpace(r.URL.Query().Get("orgId"))
			if orgID == "" {
				orgID = claims.OrgID
			}
			if _, perr := uuid.Parse(orgID); perr != nil {
				writeErr(w, http.StatusBadRequest, "INVALID_ORG_ID", "orgId must be a valid UUID", "")
				return
			}
			if orgID == systemOrgID {
				writeErr(w, http.StatusForbidden, "ORG_SCOPE_DENIED", "System organization cannot be selected as active tenant", "")
				return
			}
			if !slices.Contains(claims.OrgScope, orgID) && !slices.Contains(claims.Roles, "SYSTEM_ADMIN") {
				writeErr(w, http.StatusForbidden, "ORG_SCOPE_DENIED", "Requested organization is outside caller scope", "")
				return
			}
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		sub, cancel := hub.Subscribe(orgID)
		defer cancel()

		_, _ = fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustMarshalJSON(map[string]string{
			"organizationId": orgID,
			"status":         "connected",
		}))
		flusher.Flush()

		keepalive := time.NewTicker(20 * time.Second)
		defer keepalive.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case ev, ok := <-sub.Ch:
				if !ok {
					return
				}
				payload, err := json.Marshal(ev)
				if err != nil {
					continue
				}
				_, _ = fmt.Fprintf(w, "id: %s\ndata: %s\n\n", ev.EventID, payload)
				flusher.Flush()
			case <-keepalive.C:
				_, _ = fmt.Fprint(w, ": keepalive\n\n")
				flusher.Flush()
			}
		}
	}
}
