package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

const (
	// HeaderTraceparent is the W3C Trace Context header name.
	HeaderTraceparent = "traceparent"
	// HeaderTracestate is the W3C Trace State header name.
	HeaderTracestate = "tracestate"
)

// TraceContext holds W3C trace propagation identifiers.
type TraceContext struct {
	TraceID    string
	SpanID     string
	Flags      uint8
	TraceState string
	Remote     bool
}

// Valid reports whether TraceID (32 hex) and SpanID (16 hex) are non-empty and non-zero.
func (tc TraceContext) Valid() bool {
	return isValidHexID(tc.TraceID, 32) && isValidHexID(tc.SpanID, 16)
}

// Sampled reports whether the W3C sampled flag (0x01) is set.
func (tc TraceContext) Sampled() bool {
	return (tc.Flags & 0x01) != 0
}

// String formats tc as a W3C traceparent header value.
func (tc TraceContext) String() string {
	return FormatTraceparent(tc)
}

// ParseTraceparent parses a W3C traceparent header ("00-<32hex>-<16hex>-<2hex>").
func ParseTraceparent(raw string) (TraceContext, bool) {
	parts := strings.Split(strings.TrimSpace(raw), "-")
	if len(parts) < 4 {
		return TraceContext{}, false
	}
	version := strings.ToLower(parts[0])
	if len(version) != 2 || version == "ff" {
		return TraceContext{}, false
	}
	if _, err := hex.DecodeString(version); err != nil {
		return TraceContext{}, false
	}
	traceID := strings.ToLower(parts[1])
	spanID := strings.ToLower(parts[2])
	flagsHex := strings.ToLower(parts[3])
	if !isValidHexID(traceID, 32) || !isValidHexID(spanID, 16) || len(flagsHex) != 2 {
		return TraceContext{}, false
	}
	flagsBytes, err := hex.DecodeString(flagsHex)
	if err != nil || len(flagsBytes) != 1 {
		return TraceContext{}, false
	}
	return TraceContext{
		TraceID: traceID,
		SpanID:  spanID,
		Flags:   flagsBytes[0],
		Remote:  true,
	}, true
}

// FormatTraceparent encodes tc into a W3C traceparent header string.
func FormatTraceparent(tc TraceContext) string {
	return fmt.Sprintf("00-%s-%s-%02x", tc.TraceID, tc.SpanID, tc.Flags)
}

// NewTraceID generates a random 16-byte (32 lower hex) W3C Trace ID.
func NewTraceID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	// Guard against vanishingly unlikely all-zero ID.
	if isAllZero(b[:]) {
		b[15] = 1
	}
	return hex.EncodeToString(b[:])
}

// NewSpanID generates a random 8-byte (16 lower hex) W3C Span ID.
func NewSpanID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	if isAllZero(b[:]) {
		b[7] = 1
	}
	return hex.EncodeToString(b[:])
}

// ExtractOrGenerate parses W3C traceparent/tracestate from HTTP headers or
// generates a fresh root TraceContext if absent/malformed.
func ExtractOrGenerate(h http.Header) (parent TraceContext, child TraceContext) {
	if h != nil {
		if tc, ok := ParseTraceparent(h.Get(HeaderTraceparent)); ok {
			tc.TraceState = strings.TrimSpace(h.Get(HeaderTracestate))
			child = TraceContext{
				TraceID:    tc.TraceID,
				SpanID:     NewSpanID(),
				Flags:      tc.Flags,
				TraceState: tc.TraceState,
				Remote:     false,
			}
			return tc, child
		}
	}
	child = TraceContext{
		TraceID: NewTraceID(),
		SpanID:  NewSpanID(),
		Flags:   0x01,
		Remote:  false,
	}
	return TraceContext{}, child
}

// Inject writes W3C traceparent (and tracestate if present) onto outbound headers.
func Inject(ctx context.Context, h http.Header) {
	if h == nil {
		return
	}
	tc, ok := FromContext(ctx)
	if !ok || !tc.Valid() {
		return
	}
	h.Set(HeaderTraceparent, FormatTraceparent(tc))
	if tc.TraceState != "" {
		h.Set(HeaderTracestate, tc.TraceState)
	}
}

type ctxKey struct{}

// WithTraceContext stores tc on ctx.
func WithTraceContext(ctx context.Context, tc TraceContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, tc)
}

// FromContext retrieves the active TraceContext from ctx.
func FromContext(ctx context.Context) (TraceContext, bool) {
	if ctx == nil {
		return TraceContext{}, false
	}
	tc, ok := ctx.Value(ctxKey{}).(TraceContext)
	return tc, ok && tc.Valid()
}

// TraceID returns the active W3C traceId from ctx or empty string if none.
func TraceID(ctx context.Context) string {
	if tc, ok := FromContext(ctx); ok {
		return tc.TraceID
	}
	return ""
}

func isValidHexID(s string, expectedLen int) bool {
	if len(s) != expectedLen {
		return false
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return false
	}
	return !isAllZero(b)
}

func isAllZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}
