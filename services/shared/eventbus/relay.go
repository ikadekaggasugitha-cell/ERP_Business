package eventbus

import (
	"context"
	"log"
	"sync"
	"time"
)

// RunOutboxRelay polls drainStep on a fixed tick (and drains backlogs immediately)
// until ctx is cancelled. Implements adaptive backpressure: if drain returns >= batchSize,
// adds a small sleep to prevent memory spike on large outbox.
const minBackpressureSize = 50
const backpressureSleep = 100 * time.Millisecond

func RunOutboxRelay(ctx context.Context, service string, interval time.Duration, drainStep func(context.Context) (int, error)) {
	if interval <= 0 {
		interval = 300 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		for {
			n, err := drainStep(ctx)
			if err != nil {
				if ctx.Err() == nil {
					log.Printf("[%s-relay] drain error: %v", service, err)
				}
				break
			}
			if n == 0 || ctx.Err() != nil {
				break
			}
			// Backpressure: if batch was full, sleep before next drain to allow Kafka to catch up.
			if n >= minBackpressureSize {
				select {
				case <-ctx.Done():
					return
				case <-time.After(backpressureSleep):
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// StartOutboxRelay constructs a Publisher and starts RunOutboxRelay in a goroutine
// tracked by wg. Returns nil when brokers is empty.
func StartOutboxRelay(ctx context.Context, wg *sync.WaitGroup, service string, brokers []string, interval time.Duration, drain func(context.Context, *Publisher) (int, error)) *Publisher {
	if len(brokers) == 0 {
		return nil
	}
	pub := NewPublisher(brokers)
	if wg != nil {
		wg.Add(1)
	}
	go func() {
		if wg != nil {
			defer wg.Done()
		}
		RunOutboxRelay(ctx, service, interval, func(c context.Context) (int, error) {
			return drain(c, pub)
		})
	}()
	return pub
}

// StartConsumer runs a consumer loop in a goroutine tracked by wg,
// logging unexpected stops while ctx is not yet cancelled.
func StartConsumer(ctx context.Context, wg *sync.WaitGroup, label string, run func(context.Context) error) {
	if run == nil {
		return
	}
	if wg != nil {
		wg.Add(1)
	}
	go func() {
		if wg != nil {
			defer wg.Done()
		}
		if err := run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("%s stopped: %v", label, err)
		}
	}()
}
