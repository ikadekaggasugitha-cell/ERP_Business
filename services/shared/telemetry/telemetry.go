// Package telemetry implements W3C Trace Context (traceparent/tracestate)
// propagation and an asynchronous, zero-dependency OTLP/HTTP JSON span exporter.
// When OTEL_EXPORTER_OTLP_ENDPOINT is unset, span export is a zero-overhead no-op
// while W3C traceparent propagation remains active across HTTP boundaries.
package telemetry

import (
	"context"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// StatusUnset, StatusOK, StatusError match OTLP StatusCode values.
	StatusUnset = 0
	StatusOK    = 1
	StatusError = 2
)

type spanRecord struct {
	TraceID      string
	SpanID       string
	ParentSpanID string
	Name         string
	Kind         int // 1=INTERNAL, 2=SERVER, 3=CLIENT
	StartNano    int64
	EndNano      int64
	Attributes   map[string]string
	StatusCode   int
	StatusMsg    string
}

// Span represents an active OpenTelemetry span.
type Span struct {
	tracer *Tracer
	rec    spanRecord
	mu     sync.Mutex
	ended  bool
}

// SetAttribute records a string attribute on the span.
func (s *Span) SetAttribute(k, v string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return
	}
	if s.rec.Attributes == nil {
		s.rec.Attributes = make(map[string]string, 4)
	}
	s.rec.Attributes[k] = v
}

// SetStatus sets the span status code (StatusUnset, StatusOK, StatusError) and message.
func (s *Span) SetStatus(code int, msg string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return
	}
	s.rec.StatusCode = code
	s.rec.StatusMsg = msg
}

// End finalizes the span and enqueues it for async OTLP export if enabled.
func (s *Span) End() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.ended {
		s.mu.Unlock()
		return
	}
	s.ended = true
	s.rec.EndNano = time.Now().UTC().UnixNano()
	rec := s.rec
	s.mu.Unlock()

	if s.tracer != nil {
		s.tracer.enqueue(rec)
	}
}

// Tracer exports spans asynchronously to an OTLP/HTTP JSON collector.
type Tracer struct {
	serviceName string
	endpoint    string
	client      *http.Client
	ch          chan spanRecord
	stopCh      chan struct{}
	doneCh      chan struct{}
	closed      atomic.Bool
	flushEvery  time.Duration
	batchSize   int
}

var defaultTracer atomic.Pointer[Tracer]

// Default returns the process-wide default Tracer (may be nil / no-op).
func Default() *Tracer {
	return defaultTracer.Load()
}

// InitFromEnv configures and installs the default Tracer from environment variables:
//   - OTEL_EXPORTER_OTLP_ENDPOINT (e.g. http://otel-collector:4318)
//   - OTEL_SERVICE_NAME (overrides serviceName if set)
//
// When OTEL_EXPORTER_OTLP_ENDPOINT is unset, returns a no-op Tracer.
func InitFromEnv(serviceName string) *Tracer {
	if envName := strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME")); envName != "" {
		serviceName = envName
	}
	if serviceName == "" {
		serviceName = "erp-service"
	}
	ep := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	tr := NewTracer(serviceName, ep)
	defaultTracer.Store(tr)
	return tr
}

// NewTracer constructs a Tracer targeting endpoint (empty string = zero-overhead no-op).
func NewTracer(serviceName, endpoint string) *Tracer {
	return NewTracerWithClient(serviceName, endpoint, &http.Client{Timeout: 3 * time.Second})
}

// NewTracerWithClient constructs a Tracer with a custom HTTP client (useful for tests/mTLS).
func NewTracerWithClient(serviceName, endpoint string, client *http.Client) *Tracer {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	ep := normalizeOTLPEndpoint(endpoint)
	t := &Tracer{
		serviceName: serviceName,
		endpoint:    ep,
		client:      client,
		flushEvery:  2 * time.Second,
		batchSize:   64,
	}
	if ep == "" {
		return t
	}
	t.ch = make(chan spanRecord, 1024)
	t.stopCh = make(chan struct{})
	t.doneCh = make(chan struct{})
	go t.loop()
	return t
}

// Enabled reports whether OTLP export is configured.
func (t *Tracer) Enabled() bool {
	return t != nil && t.endpoint != ""
}

// StartSpan starts a child span under ctx (using the default tracer if t is nil).
func (t *Tracer) StartSpan(ctx context.Context, name string, kind int, parentSpanID string) (context.Context, *Span) {
	if t == nil {
		t = Default()
	}
	tc, ok := FromContext(ctx)
	if !ok {
		tc = TraceContext{
			TraceID: NewTraceID(),
			SpanID:  NewSpanID(),
			Flags:   0x01,
		}
		ctx = WithTraceContext(ctx, tc)
	}
	if !t.Enabled() {
		return ctx, nil
	}
	sp := &Span{
		tracer: t,
		rec: spanRecord{
			TraceID:      tc.TraceID,
			SpanID:       tc.SpanID,
			ParentSpanID: parentSpanID,
			Name:         name,
			Kind:         kind,
			StartNano:    time.Now().UTC().UnixNano(),
		},
	}
	return ctx, sp
}

// StartSpan starts a span on the default Tracer.
func StartSpan(ctx context.Context, name string, kind int, parentSpanID string) (context.Context, *Span) {
	return Default().StartSpan(ctx, name, kind, parentSpanID)
}

func (t *Tracer) enqueue(rec spanRecord) {
	if !t.Enabled() || t.closed.Load() {
		return
	}
	select {
	case t.ch <- rec:
	default:
		// Non-blocking drop under backpressure so tracing never degrades request latency.
	}
}

func (t *Tracer) loop() {
	defer close(t.doneCh)
	ticker := time.NewTicker(t.flushEvery)
	defer ticker.Stop()
	batch := make([]spanRecord, 0, t.batchSize)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		t.exportBatch(batch)
		batch = batch[:0]
	}

	for {
		select {
		case rec := <-t.ch:
			batch = append(batch, rec)
			if len(batch) >= t.batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-t.stopCh:
			for {
				select {
				case rec := <-t.ch:
					batch = append(batch, rec)
					if len(batch) >= t.batchSize {
						flush()
					}
				default:
					flush()
					return
				}
			}
		}
	}
}

// Shutdown flushes queued spans and stops the background exporter goroutine.
func (t *Tracer) Shutdown(ctx context.Context) error {
	if !t.Enabled() {
		return nil
	}
	if !t.closed.CompareAndSwap(false, true) {
		return nil
	}
	close(t.stopCh)
	select {
	case <-t.doneCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
