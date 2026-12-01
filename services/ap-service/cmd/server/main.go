package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/mdcache"
	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/ap_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	repo := repository.NewInvoiceRepository(db)

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "ap-service", brokers, 300*time.Millisecond, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, 50, p)
	})

	var cons *consumer.Consumer
	var mdc *mdcache.Consumer
	if len(brokers) > 0 {
		cons = consumer.New(repo, brokers)
		eventbus.StartConsumer(ctx, &wg, "ap consumer", cons.Run)

		mdc = mdcache.New(repo, brokers)
		eventbus.StartConsumer(ctx, &wg, "ap mdcache consumer", mdc.Run)
	}

	mux := http.NewServeMux()
	httpapi.NewServer(repo).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "ap-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	handler := metrics.Wrap(httpx.Middleware(mux))
	httpx.ServeHTTP(ctx, cancel, "ap-service", addr, handler, &wg, func() {
		if mdc != nil {
			_ = mdc.Close()
		}
		if cons != nil {
			_ = cons.Close()
		}
		if pub != nil {
			_ = pub.Close()
		}
		db.Close()
	})
}
