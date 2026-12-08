// Package mdcache refreshes sales local masterdata_cache on masterdata.party.upserted.
package mdcache

import (
	"context"

	"github.com/google/uuid"

	sharedmd "github.com/sinergiinvestasiproperti/erp/services/shared/mdcache"
)

// PartyCacheStore persists masterdata party replication events into local cache.
type PartyCacheStore interface {
	ConsumeAndCacheParty(ctx context.Context, orgID, eventID, partyID uuid.UUID, eventType, code, name, partyType, creditLimit string, isCreditBlocked bool) error
}

type Consumer struct{ *sharedmd.PartyConsumer }

func New(store PartyCacheStore) *Consumer {
	return &Consumer{sharedmd.NewPartyConsumer(nil, "sales-service-mdcache", func(ctx context.Context, ev sharedmd.PartyEvent) error {
		return store.ConsumeAndCacheParty(ctx, ev.OrganizationID, ev.EventID, ev.PartyID, ev.EventType, ev.Code, ev.Name, ev.PartyType, ev.CreditLimit, ev.IsCreditBlocked)
	})}
}

func (c *Consumer) Topics() []string { return sharedmd.PartyTopics }
