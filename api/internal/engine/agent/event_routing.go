package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type eventRouting struct {
	routing  mapping.OutboundRouting
	outbound mapping.Outbound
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
