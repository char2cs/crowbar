package outboundmap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Routing struct {
	descriptor *descriptor.Descriptor
}

func NewRouting(d *descriptor.Descriptor) Routing {
	return Routing{descriptor: d}
}

func (r Routing) TransportFor(canonical string) string {
	return r.descriptor.TransportFor(canonical)
}

func (r Routing) EventSurfaces(canonical string) []string {
	return r.descriptor.EventSurfaces(canonical)
}

func (r Routing) OpensTurn(canonical string) bool {
	return r.descriptor.Events[canonical].OpensTurn
}

func (r Routing) SurfaceChannel(surface string) string {
	return string(r.descriptor.SurfaceChannel(surface))
}
