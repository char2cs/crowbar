package lookup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type descriptorLookup struct {
	registry descriptor.Registry
}

func NewDescriptors(
	registry descriptor.Registry,
) supplier.Descriptors {
	return descriptorLookup{registry: registry}
}

func NewOverrideCheck(
	registry descriptor.Registry,
) func(
	raw []byte,
) bool {
	return descriptorLookup{registry: registry}.acceptsOverride
}

func (d descriptorLookup) Get(
	ctx context.Context,
	providerID string,
) (
	*descriptor.Descriptor,
	error,
) {
	return d.registry.Get(ctx, providerID, d.acceptsOverride)
}

func (d descriptorLookup) acceptsOverride(
	raw []byte,
) bool {
	_, failures := d.registry.Validate(raw)
	return len(failures) == 0
}
