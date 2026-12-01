// inventory-service entrypoint: PostgreSQL RLS pool, REST API, outbox relay, Saga/GR/mdcache consumers.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/mdcache"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/inventory_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()
	repo := repository.NewStockRepository(db)

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "inventory-service", brokers, 2*time.Second, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, p, 100)
	})
	var cons *consumer.Consumer
	var mdc *mdcache.Consumer
	if len(brokers) > 0 {
		log.Printf("outbox relay -> kafka %v", brokers)

		cons = consumer.New(repo, brokers)
		log.Printf("inventory consumer <- kafka %v topics=%v", brokers, consumer.Topics)
		eventbus.StartConsumer(ctx, &wg, "consumer", cons.Run)

		mdc = mdcache.New(repo, brokers)
		log.Printf("inventory mdcache consumer <- kafka %v topics=%v", brokers, mdcache.Topics)
		eventbus.StartConsumer(ctx, &wg, "mdcache consumer", mdc.Run)
	}

	mux := http.NewServeMux()
	httpapi.NewServer(repo).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "inventory-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	httpx.ServeHTTP(ctx, cancel, "inventory-service", addr, metrics.Wrap(httpx.Middleware(mux)), &wg, func() {
		if pub != nil {
			_ = pub.Close()
		}
		if cons != nil {
			_ = cons.Close()
		}
		if mdc != nil {
			_ = mdc.Close()
		}
	})
}
