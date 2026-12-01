// Package mdcache refreshes pr.masterdata_cache on masterdata.party.upserted.
package mdcache

import (
	"context"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	sharedmd "github.com/sinergiinvestasiproperti/erp/services/shared/mdcache"
)

var Topics = sharedmd.PartyTopics

// PartyCacheStore persists deduplicated party cache updates.
type PartyCacheStore interface {
	ConsumeAndCacheParty(ctx context.Context, scope []uuid.UUID, ev procurementdb.MarkEventProcessedParams, c procurementdb.UpsertMasterdataCacheParams) (int64, error)
}

type Consumer struct{ *sharedmd.PartyConsumer }

func New(repo PartyCacheStore, brokers []string) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(brokers, "procurement-service-mdcache", func(ctx context.Context, ev sharedmd.PartyEvent) error {
		_, err := repo.ConsumeAndCacheParty(ctx, []uuid.UUID{ev.OrganizationID},
			procurementdb.MarkEventProcessedParams{EventID: ev.EventID, EventType: ev.EventType},
			procurementdb.UpsertMasterdataCacheParams{OrganizationID: ev.OrganizationID, PartyID: ev.PartyID, Code: ev.Code, Name: ev.Name, PartyType: ev.PartyType})
		return err
	})}
}
