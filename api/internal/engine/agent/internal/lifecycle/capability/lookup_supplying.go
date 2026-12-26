package capability

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type lookupSupplying struct {
	records     supplier.Records
	lastActive  func(ctx context.Context, threadID string) (providerID string, err error)
	descriptors supplier.Descriptors
}

func NewLookup(
	records supplier.Records,
	lastActive func(ctx context.Context, threadID string) (providerID string, err error),
	descriptors supplier.Descriptors,
) Lookup {
	return &lookupSupplying{records: records, lastActive: lastActive, descriptors: descriptors}
}

func (c *lookupSupplying) Of(
	ctx context.Context,
	threadID string,
) (
	view capcall.CapabilitiesView,
	err error,
) {
	record, err := c.records.Get(ctx, threadID)
	if err != nil {
		return capcall.CapabilitiesView{}, fmt.Errorf("thread: %w", err)
	}
	providerID, err := c.lastActive(ctx, threadID)
	if err != nil {
		return capcall.CapabilitiesView{}, fmt.Errorf("provider: %w", err)
	}
	d, err := c.descriptors.Get(ctx, providerID)
	if err != nil {
		return capcall.CapabilitiesView{}, fmt.Errorf("resolve descriptor: %w", err)
	}
	return capcall.CapabilitiesView{Record: record, Descriptor: d}, nil
}
