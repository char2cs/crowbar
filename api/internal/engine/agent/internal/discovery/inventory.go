package discovery

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type Inventory struct {
	live *Discovery
}

func NewInventory(
	live *Discovery,
) *Inventory {
	return &Inventory{live: live}
}

func (i *Inventory) Models(
	d *descriptor.Descriptor,
) []string {
	if i.discovers(d) {
		return i.live.Models(d.ID)
	}
	return Models(d)
}

func (i *Inventory) Efforts(
	d *descriptor.Descriptor,
	model string,
) []string {
	if i.discovers(d) {
		return i.live.Efforts(d.ID, model)
	}
	return Efforts(d, model)
}

func (i *Inventory) DefaultModel(
	d *descriptor.Descriptor,
) string {
	if i.discovers(d) {
		return i.live.DefaultModel(d.ID)
	}
	return ""
}

func (i *Inventory) DefaultEffort(
	d *descriptor.Descriptor,
	model string,
) string {
	if i.discovers(d) {
		return i.live.DefaultEffort(d.ID, model)
	}
	return ""
}

func (i *Inventory) discovers(
	d *descriptor.Descriptor,
) bool {
	return i.live != nil && (declaresDiscovery(d) || declaresManifest(d))
}
