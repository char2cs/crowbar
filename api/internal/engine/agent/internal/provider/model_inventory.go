package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type ModelInventory interface {
	Models(d *descriptor.Descriptor) []string
	DefaultModel(d *descriptor.Descriptor) string
	Refresh(ctx context.Context, d *descriptor.Descriptor)
}
