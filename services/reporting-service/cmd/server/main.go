package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/consumer"
	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/reporting_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	repo := repository.NewSnapshotRepository(db)

	var wg sync.WaitGroup
	var cons *consumer.Consumer
	if len(brokers) > 0 {
		cons = consumer.New(repo, brokers)
		eventbus.StartConsumer(ctx, &wg, "reporting consumer", cons.Run)
	}

	mux := http.NewServeMux()
	httpapi.NewServer(repo).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "reporting-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	handler := metrics.Wrap(httpx.Middleware(mux))
	httpx.ServeHTTP(ctx, cancel, "reporting-service", addr, handler, &wg, func() {
		if cons != nil {
			_ = cons.Close()
		}
		db.Close()
	})
}
