package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/mdcache"
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/sales_db?sslmode=disable")
	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("sales-service db init: %v", err)
	}
	defer db.Close()

	repo := repository.NewSalesOrderRepository(db)
	brokers := httpx.SplitCSV(httpx.Getenv("KAFKA_BROKERS", "localhost:9092"))

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "sales-service", brokers, 300*time.Millisecond, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, 50, p)
	})
	var compReader, mdReader *eventbus.Consumer
	if len(brokers) > 0 {
		compCons := consumer.New(repo)
		compReader = eventbus.NewConsumer(brokers, "sales-service-compensation-v1", compCons.Topics())
		eventbus.StartConsumer(ctx, &wg, "[sales-consumer]", func(c context.Context) error {
			return compReader.Run(c, compCons.Handle)
		})
		mdCons := mdcache.New(repo)
		mdReader = eventbus.NewConsumer(brokers, "sales-service-mdcache-v1", mdCons.Topics())
		eventbus.StartConsumer(ctx, &wg, "[sales-mdcache]", func(c context.Context) error {
			return mdReader.Run(c, mdCons.Handle)
		})
	}

	metrics := httpx.NewMetrics("sales-service")
	router := httpapi.NewRouter(
		repo,
		metrics,
		func(c context.Context) error { return db.Ping(c) },
		func(c context.Context) error { return eventbus.CheckBrokers(c, brokers) },
	)

	addr := httpx.Getenv("HTTP_ADDR", ":8092")
	httpx.ServeHTTP(ctx, cancel, "sales-service", addr, router, &wg, func() {
		if compReader != nil {
			_ = compReader.Close()
		}
		if mdReader != nil {
			_ = mdReader.Close()
		}
		if pub != nil {
			_ = pub.Close()
		}
	})
}
