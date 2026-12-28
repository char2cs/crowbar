package modelcatalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/inventory"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/lookup"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type inventorying struct {
	live     lookup.Discovery
	home     string
	manifest []byte
}

func NewInventory(
	live lookup.Discovery,
	home string,
	manifest []byte,
) inventory.Inventory {
	i := &inventorying{live: live, home: home, manifest: manifest}
	return inventory.Inventory{ModelInventory: i, EffortInventory: i, Refresher: i}
}

func (i *inventorying) Refresh(
	ctx context.Context,
	d *descriptor.Descriptor,
) {
	if i.live.Lifecycle == nil {
		return
	}
	detached := context.WithoutCancel(ctx)
	i.live.Refresh(detached, d, i.home)
	i.live.RefreshManifest(detached, d, i.home, i.manifest)
}

func (i *inventorying) Forget(id string) error {
	if i.live.Lifecycle == nil {
		return nil
	}
	return i.live.Forget(id, i.home)
}

func (i *inventorying) Models(
	d *descriptor.Descriptor,
) []string {
	if i.discovers(d) {
		return i.live.Models(d.ID)
	}
	return Models(d)
}

func (i *inventorying) Efforts(
	d *descriptor.Descriptor,
	model string,
) []string {
	if i.discovers(d) {
		return i.live.Efforts(d.ID, model)
	}
	return Efforts(d, model)
}

func (i *inventorying) DefaultModel(
	d *descriptor.Descriptor,
) string {
	if i.discovers(d) {
		return i.live.DefaultModel(d.ID)
	}
	return ""
}

func (i *inventorying) DefaultEffort(
	d *descriptor.Descriptor,
	model string,
) string {
	if i.discovers(d) {
		return i.live.DefaultEffort(d.ID, model)
	}
	return ""
}

func (i *inventorying) discovers(
	d *descriptor.Descriptor,
) bool {
	return i.live.Lifecycle != nil && (declaresDiscovery(d) || declaresManifest(d))
}
