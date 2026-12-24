// job-scheduler-service entrypoint: PostgreSQL RLS pool, REST API for
// application jobs & number ranges, plus transactional outbox relay.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/job_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	repo := repository.NewJobRepository(db)

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "job-scheduler-service", brokers, 300*time.Millisecond, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, 50, p)
	})
	if len(brokers) > 0 {
		log.Printf("job-scheduler-service outbox relay -> kafka %v", brokers)
	}

	mux := http.NewServeMux()
	httpapi.NewServer(repo).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "job-scheduler-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	httpx.ServeHTTP(ctx, cancel, "job-scheduler-service", addr, metrics.Wrap(httpx.Middleware(mux)), &wg, func() {
		if pub != nil {
			_ = pub.Close()
		}
		db.Close()
	})
}
