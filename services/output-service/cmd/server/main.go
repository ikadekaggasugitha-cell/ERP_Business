// output-service entrypoint: PostgreSQL RLS pool, REST API for output
// templates/rules/jobs, outbox relay and domain-event consumer.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/dms"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/render"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/output_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	repo := repository.NewOutputRepository(db)
	renderer := render.NewService(repo, dms.NewFromEnv())

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "output-service", brokers, 300*time.Millisecond, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, 50, p)
	})
	var oc *consumer.Consumer
	if len(brokers) > 0 {
		log.Printf("output-service outbox relay -> kafka %v", brokers)
		oc = consumer.New(repo, renderer, brokers)
		log.Printf("output-service consumer <- kafka %v topics=%v", brokers, consumer.Topics)
		eventbus.StartConsumer(ctx, &wg, "output consumer", oc.Run)
	}

	mux := http.NewServeMux()
	httpapi.NewServer(repo, renderer).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "output-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	httpx.ServeHTTP(ctx, cancel, "output-service", addr, metrics.Wrap(httpx.Middleware(mux)), &wg, func() {
		if oc != nil {
			_ = oc.Close()
		}
		if pub != nil {
			_ = pub.Close()
		}
		db.Close()
	})
}
