package outboundmap

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type OutboundRouting struct {
	descriptor *descriptor.Descriptor
}

func NewOutboundRouting(d *descriptor.Descriptor) OutboundRouting {
	return OutboundRouting{descriptor: d}
}

func (r OutboundRouting) TransportFor(canonical string) string {
	return r.descriptor.TransportFor(canonical)
}

func (r OutboundRouting) EventSurfaces(canonical string) []string {
	return r.descriptor.EventSurfaces(canonical)
}

func (r OutboundRouting) OpensTurn(canonical string) bool {
	return r.descriptor.Events[canonical].OpensTurn
}

func (r OutboundRouting) SurfaceChannel(surface string) string {
	return string(r.descriptor.SurfaceChannel(surface))
}
