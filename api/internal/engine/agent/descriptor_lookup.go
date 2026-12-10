package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type descriptorLookup struct {
	registry *descriptor.Registry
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
