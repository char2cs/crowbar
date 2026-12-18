package capability

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
)

type CapabilitiesContext struct {
	Records     spawnport.SpawnRecords
	Providers   CapabilitiesProvider
	descriptors spawnport.SpawnDescriptors
}

func NewCapabilitiesContext(
	records spawnport.SpawnRecords,
	providers CapabilitiesProvider,
	descriptors spawnport.SpawnDescriptors,
) *CapabilitiesContext {
	return &CapabilitiesContext{Records: records, Providers: providers, descriptors: descriptors}
}

func (c *CapabilitiesContext) Of(
	ctx context.Context,
	threadID string,
) (
	view CapabilitiesView,
	err error,
) {
	record, err := c.Records.Get(ctx, threadID)
	if err != nil {
		return CapabilitiesView{}, fmt.Errorf("thread: %w", err)
	}
	providerID, err := c.Providers.LastActive(ctx, threadID)
	if err != nil {
		return CapabilitiesView{}, fmt.Errorf("provider: %w", err)
	}
	d, err := c.descriptors.Get(ctx, providerID)
	if err != nil {
		return CapabilitiesView{}, fmt.Errorf("resolve descriptor: %w", err)
	}
	return CapabilitiesView{Record: record, Descriptor: d}, nil
}
