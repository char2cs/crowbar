package lifecycle

import (
	"context"
	"fmt"
)

type CapabilitiesContext struct {
	records     SpawnRecords
	providers   CapabilitiesProvider
	descriptors SpawnDescriptors
}

func NewCapabilitiesContext(
	records SpawnRecords,
	providers CapabilitiesProvider,
	descriptors SpawnDescriptors,
) *CapabilitiesContext {
	return &CapabilitiesContext{records: records, providers: providers, descriptors: descriptors}
}

func (c *CapabilitiesContext) Of(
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
