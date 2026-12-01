// masterdata-service entrypoint: pool + REST API + outbox->Kafka relay.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/httpapi"
	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func main() {
	dsn := httpx.Getenv("DATABASE_URL", "postgres://erp_app_rw@localhost:5432/masterdata_db?sslmode=disable")
	addr := httpx.Getenv("HTTP_ADDR", ":8080")
	brokers := httpx.SplitCSV(os.Getenv("KAFKA_BROKERS"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := platform.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	repo := repository.NewPartyRepository(db)

	var wg sync.WaitGroup
	pub := eventbus.StartOutboxRelay(ctx, &wg, "masterdata-service", brokers, 300*time.Millisecond, func(c context.Context, p *eventbus.Publisher) (int, error) {
		return repo.DrainAndPublish(c, 50, p)
	})

	mux := http.NewServeMux()
	httpapi.NewServer(repo).Register(mux)
	metrics := httpx.RegisterOpsRoutes(mux, "masterdata-service", db.Ping, func(c context.Context) error {
		return eventbus.CheckBrokers(c, brokers)
	})

	httpx.ServeHTTP(ctx, cancel, "masterdata-service", addr, metrics.Wrap(httpx.Middleware(mux)), &wg, func() {
		if pub != nil {
			_ = pub.Close()
		}
		db.Close()
	})
}
