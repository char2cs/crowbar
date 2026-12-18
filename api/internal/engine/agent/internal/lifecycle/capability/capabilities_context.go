package capability

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
)

type CapabilitiesContext interface {
	Of(
		ctx context.Context,
		threadID string,
	) (
		view CapabilitiesView,
		err error,
	)
}

type capabilitiesContext struct {
	records     spawnport.SpawnRecords
	providers   CapabilitiesProvider
	descriptors spawnport.SpawnDescriptors
}

func NewCapabilitiesContext(
	records spawnport.SpawnRecords,
	providers CapabilitiesProvider,
	descriptors spawnport.SpawnDescriptors,
) CapabilitiesContext {
	return &capabilitiesContext{records: records, providers: providers, descriptors: descriptors}
}

func (c *capabilitiesContext) Of(
	ctx context.Context,
	threadID string,
) (
	view CapabilitiesView,
	err error,
) {
	record, err := c.records.Get(ctx, threadID)
	if err != nil {
		return CapabilitiesView{}, fmt.Errorf("thread: %w", err)
	}
	providerID, err := c.providers.LastActive(ctx, threadID)
	if err != nil {
		return CapabilitiesView{}, fmt.Errorf("provider: %w", err)
	}
	d, err := c.descriptors.Get(ctx, providerID)
	if err != nil {
		return CapabilitiesView{}, fmt.Errorf("resolve descriptor: %w", err)
	}
	return CapabilitiesView{Record: record, Descriptor: d}, nil
}
