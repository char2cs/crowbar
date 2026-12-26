package spec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func (d *Descriptor) SurfaceStartHere(name string) bool {
	surface, ok := d.Surfaces[name]
	return ok && surface.StartHere
}

func (d *Descriptor) SurfaceChannel(name string) wire.Channel {
	return d.Surfaces[name].Channel
}
