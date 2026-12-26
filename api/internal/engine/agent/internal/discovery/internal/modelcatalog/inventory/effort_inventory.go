package inventory

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type EffortInventory interface {
	Efforts(
		d *descriptor.Descriptor,
		model string,
	) []string
	DefaultEffort(
		d *descriptor.Descriptor,
		model string,
	) string
}
