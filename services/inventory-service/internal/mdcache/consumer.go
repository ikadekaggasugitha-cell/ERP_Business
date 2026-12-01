// Package mdcache refreshes inv.masterdata_cache on masterdata.party.upserted.
package mdcache

import (
	"context"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	sharedmd "github.com/sinergiinvestasiproperti/erp/services/shared/mdcache"
)

var Topics = sharedmd.PartyTopics

// PartyCacheStore persists deduplicated party cache updates.
type PartyCacheStore interface {
	ConsumeAndCacheParty(ctx context.Context, scope []uuid.UUID, mark inventorydb.MarkEventProcessedParams, up inventorydb.UpsertMasterdataCacheParams) (bool, error)
}

type Consumer struct{ *sharedmd.PartyConsumer }

func New(repo PartyCacheStore, brokers []string) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(brokers, "inventory-service-mdcache", func(ctx context.Context, ev sharedmd.PartyEvent) error {
		_, err := repo.ConsumeAndCacheParty(ctx, []uuid.UUID{ev.OrganizationID},
			inventorydb.MarkEventProcessedParams{EventID: ev.EventID, EventType: ev.EventType},
			inventorydb.UpsertMasterdataCacheParams{OrganizationID: ev.OrganizationID, PartyID: ev.PartyID, Code: ev.Code, Name: ev.Name, PartyType: ev.PartyType})
		return err
	})}
}
