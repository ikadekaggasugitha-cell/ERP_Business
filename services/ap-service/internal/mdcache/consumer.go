// Package mdcache refreshes ap.masterdata_cache on masterdata.party.upserted.
package mdcache

import (
	"context"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/apdb"
	sharedmd "github.com/sinergiinvestasiproperti/erp/services/shared/mdcache"
)

var Topics = sharedmd.PartyTopics

// Store abstracts cache upsert persistence for testing.
type Store interface {
	ConsumeAndCacheParty(ctx context.Context, scope []uuid.UUID, mark apdb.MarkEventProcessedParams, up apdb.UpsertMasterdataCacheParams) (bool, error)
}

type Consumer struct{ *sharedmd.PartyConsumer }

func New(repo Store, brokers []string) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(brokers, "ap-service-mdcache", bind(repo))}
}

func NewHandler(repo Store) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(nil, "ap-service-mdcache", bind(repo))}
}

func bind(repo Store) func(context.Context, sharedmd.PartyEvent) error {
	return func(ctx context.Context, ev sharedmd.PartyEvent) error {
		_, err := repo.ConsumeAndCacheParty(ctx, []uuid.UUID{ev.OrganizationID},
			apdb.MarkEventProcessedParams{EventID: ev.EventID, EventType: ev.EventType},
			apdb.UpsertMasterdataCacheParams{OrganizationID: ev.OrganizationID, PartyID: ev.PartyID, Code: ev.Code, Name: ev.Name, PartyType: ev.PartyType})
		return err
	}
}
