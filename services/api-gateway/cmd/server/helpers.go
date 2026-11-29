package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
)

func handleOpenAPISpec() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		candidates := []string{}
		if envPath := strings.TrimSpace(os.Getenv("OPENAPI_SPEC_PATH")); envPath != "" {
			candidates = append(candidates, envPath)
		}
		candidates = append(candidates,
			"docs/openapi/erp-api-v1.openapi.yaml",
			"../../docs/openapi/erp-api-v1.openapi.yaml",
			"../../../docs/openapi/erp-api-v1.openapi.yaml",
			"../../../../docs/openapi/erp-api-v1.openapi.yaml",
			"/app/docs/openapi/erp-api-v1.openapi.yaml",
		)
		for _, p := range candidates {
			if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
				w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
				w.Header().Set("Cache-Control", "public, max-age=300")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)
				return
			}
		}
		writeErr(w, http.StatusNotFound, "OPENAPI_NOT_FOUND", "OpenAPI specification file not found", "")
	}
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func validUUIDOrDefault(v, d string) string {
	v = strings.TrimSpace(v)
	if _, err := uuid.Parse(v); err == nil {
		return v
	}
	return d
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg, corrID string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":          code,
			"message":       msg,
			"correlationId": corrID,
		},
	})
}

func mustMarshalJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func strPtr(s string) *string { return &s }
