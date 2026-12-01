// Package mdcache refreshes ar.masterdata_cache on masterdata.party.upserted.
package mdcache

import (
	"context"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/ardb"
	sharedmd "github.com/sinergiinvestasiproperti/erp/services/shared/mdcache"
)

var Topics = sharedmd.PartyTopics

// Store abstracts cache persistence for testing.
type Store interface {
	ConsumeAndCacheParty(ctx context.Context, scope []uuid.UUID, mark ardb.MarkEventProcessedParams, up ardb.UpsertMasterdataCacheParams) (bool, error)
}

type Consumer struct{ *sharedmd.PartyConsumer }

func New(repo Store, brokers []string) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(brokers, "ar-service-mdcache", bind(repo))}
}

func NewHandler(repo Store) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(nil, "ar-service-mdcache", bind(repo))}
}

func bind(repo Store) func(context.Context, sharedmd.PartyEvent) error {
	return func(ctx context.Context, ev sharedmd.PartyEvent) error {
		_, err := repo.ConsumeAndCacheParty(ctx, []uuid.UUID{ev.OrganizationID},
			ardb.MarkEventProcessedParams{EventID: ev.EventID, EventType: ev.EventType},
			ardb.UpsertMasterdataCacheParams{OrganizationID: ev.OrganizationID, PartyID: ev.PartyID, Code: ev.Code, Name: ev.Name, PartyType: ev.PartyType})
		return err
	}
}
