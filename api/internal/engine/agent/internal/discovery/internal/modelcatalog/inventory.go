package modelcatalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Inventory struct {
	live     *Discovery
	home     string
	manifest []byte
}

func NewInventory(
	live *Discovery,
	home string,
	manifest []byte,
) *Inventory {
	return &Inventory{live: live, home: home, manifest: manifest}
}

func (i *Inventory) Refresh(
	ctx context.Context,
	d *descriptor.Descriptor,
) {
	if i.live == nil {
		return
	}
	detached := context.WithoutCancel(ctx)
	i.live.Refresh(detached, d, i.home)
	i.live.RefreshManifest(detached, d, i.home, i.manifest)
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
	return i.live != nil && (modelprobe.DeclaresDiscovery(d) || modelprobe.DeclaresManifest(d))
}
