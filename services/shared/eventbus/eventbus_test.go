package eventbus

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTopicAndDLQMapping(t *testing.T) {
	if got := TopicFor("gl.journal.posted"); got != "erp.gl.journal.posted.v1" {
		t.Fatalf("TopicFor = %q", got)
	}
	if got := DLQTopic("erp.gl.journal.posted.v1"); got != "erp.gl.journal.posted.v1.dlq" {
		t.Fatalf("DLQTopic = %q", got)
	}
}

func TestPartitionKeyCombinesOrgAndAggregate(t *testing.T) {
	if got := PartitionKey("org-1", "agg-9"); got != "org-1:agg-9" {
		t.Fatalf("PartitionKey = %q, want org-1:agg-9", got)
	}
	if got := PartitionKey("org-1", ""); got != "org-1" {
		t.Fatalf("PartitionKey org only = %q, want org-1", got)
	}
	if got := PartitionKey("", "agg-9"); got != "agg-9" {
		t.Fatalf("PartitionKey agg only = %q, want agg-9", got)
	}
}

func TestStartOutboxRelay(t *testing.T) {
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Empty brokers returns nil without starting goroutine.
	if pub := StartOutboxRelay(ctx, &wg, "test-svc", nil, 10*time.Millisecond, func(context.Context, *Publisher) (int, error) {
		t.Error("drain should not be called when brokers is empty")
		return 0, nil
	}); pub != nil {
		t.Fatalf("expected nil publisher for empty brokers, got %v", pub)
	}
	wg.Wait()

	// Non-empty brokers starts relay, passes non-nil publisher, and exits on cancel.
	called := make(chan struct{}, 1)
	var sawPub atomic.Bool
	pub := StartOutboxRelay(ctx, &wg, "test-svc", []string{"127.0.0.1:9092"}, 10*time.Millisecond, func(c context.Context, p *Publisher) (int, error) {
		if p != nil {
			sawPub.Store(true)
		}
		select {
		case called <- struct{}{}:
		default:
		}
		return 0, nil
	})
	if pub == nil {
		t.Fatal("expected non-nil publisher")
	}
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for outbox drain invocation")
	}
	if !sawPub.Load() {
		t.Fatal("expected non-nil *Publisher passed to drain")
	}
	cancel()
	wg.Wait()
	if err := pub.Close(); err != nil {
		t.Fatalf("pub.Close: %v", err)
	}
}

func TestStartConsumer(t *testing.T) {
	var buf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(origOut)

	var wg sync.WaitGroup

	// Unexpected error while ctx is active gets logged with "<label> stopped: %v".
	StartConsumer(context.Background(), &wg, "ap consumer", func(context.Context) error {
		return errors.New("broker reset")
	})
	wg.Wait()
	if !strings.Contains(buf.String(), "ap consumer stopped: broker reset") {
		t.Fatalf("expected stop log message, got %q", buf.String())
	}

	// Error after ctx cancellation is silent.
	buf.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	StartConsumer(ctx, &wg, "quiet consumer", func(c context.Context) error {
		return c.Err()
	})
	wg.Wait()
	if buf.Len() != 0 {
		t.Fatalf("expected no log when ctx already cancelled, got %q", buf.String())
	}

	// Nil run func is a safe no-op.
	StartConsumer(context.Background(), &wg, "nil consumer", nil)
	wg.Wait()
}
