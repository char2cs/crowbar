package inventory

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type ModelInventory interface {
	Models(d *descriptor.Descriptor) []string
	DefaultModel(d *descriptor.Descriptor) string
}
