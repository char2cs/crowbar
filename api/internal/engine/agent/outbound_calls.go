package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type outboundCalls func(d *descriptor.Descriptor) mapping.Outbound

func (o outboundCalls) OutboundCall(
	d *descriptor.Descriptor,
	kind string,
	values map[string]string,
) (
	wire string,
	payload map[string]string,
	ok bool,
) {
	return o(d).Call(kind, values)
}
