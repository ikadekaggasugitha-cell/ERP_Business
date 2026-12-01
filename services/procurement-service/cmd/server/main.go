// procurement-service entrypoint: PostgreSQL RLS pool, REST API, outbox relay, and mdcache consumer.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/mdcache"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/procurement_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()
	repo := repository.NewPurchaseOrderRepository(db)

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "procurement-service", brokers, 2*time.Second, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, p, 100)
	})
	var mdc *mdcache.Consumer
	var wfc *consumer.Consumer
	if len(brokers) > 0 {
		log.Printf("outbox relay -> kafka %v", brokers)

		mdc = mdcache.New(repo, brokers)
		log.Printf("procurement mdcache consumer <- kafka %v topics=%v", brokers, mdcache.Topics)
		eventbus.StartConsumer(ctx, &wg, "mdcache consumer", mdc.Run)

		wfc = consumer.New(repo, brokers)
		log.Printf("procurement workflow consumer <- kafka %v topics=%v", brokers, consumer.Topics)
		eventbus.StartConsumer(ctx, &wg, "workflow consumer", wfc.Run)
	}

	mux := http.NewServeMux()
	httpapi.NewServer(repo).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "procurement-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	httpx.ServeHTTP(ctx, cancel, "procurement-service", addr, metrics.Wrap(httpx.Middleware(mux)), &wg, func() {
		if pub != nil {
			_ = pub.Close()
		}
		if mdc != nil {
			_ = mdc.Close()
		}
		if wfc != nil {
			_ = wfc.Close()
		}
	})
}
