package relay

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func OutboundCall(
	d *descriptor.Descriptor,
	kind string,
	values map[string]string,
) (
	wire string,
	payload map[string]string,
	ok bool,
) {
	return mapping.NewOutbound(d).Call(kind, values)
}
