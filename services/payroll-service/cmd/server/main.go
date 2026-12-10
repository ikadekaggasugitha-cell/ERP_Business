package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	piiKeyring, err := platform.LoadPIIKeyring()
	if err != nil {
		log.Fatalf("payroll-service pii keyring init: %v", err)
	}
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/payroll_db?sslmode=disable")
	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("payroll-service db init: %v", err)
	}
	defer db.Close()

	repo := repository.NewPayrollRunRepository(db, piiKeyring)
	brokers := httpx.SplitCSV(httpx.Getenv("KAFKA_BROKERS", "localhost:9092"))
	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "payroll-service", brokers, 300*time.Millisecond, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, 50, p)
	})
	var cons *consumer.Consumer
	if len(brokers) > 0 {
		cons = consumer.New(repo, brokers)
		eventbus.StartConsumer(ctx, &wg, "[payroll-service] consumer", cons.Run)
	}

	metrics := httpx.NewMetrics("payroll-service")
	router := httpapi.NewRouter(
		repo,
		metrics,
		func(c context.Context) error { return db.Ping(c) },
		func(c context.Context) error { return eventbus.CheckBrokers(c, brokers) },
	)

	addr := httpx.Getenv("HTTP_ADDR", ":8098")
	httpx.ServeHTTP(ctx, cancel, "payroll-service", addr, router, &wg, func() {
		if cons != nil {
			_ = cons.Close()
		}
		if pub != nil {
			_ = pub.Close()
		}
	})
}
