package lookup

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
)

type eventRouting struct {
	routing  mapping.OutboundRouting
	outbound mapping.Outbound
}

func NewEventRouting(
	routing mapping.OutboundRouting,
	outbound mapping.Outbound,
) event.Routing {
	return eventRouting{routing: routing, outbound: outbound}
}

func (e eventRouting) EventSurfaces(
	kind string,
) []string {
	return e.routing.EventSurfaces(kind)
}

func (e eventRouting) OutboundCall(
	kind string,
	values map[string]string,
) (
	wire string,
	payload map[string]string,
	ok bool,
) {
	return e.outbound.Call(kind, values)
}
