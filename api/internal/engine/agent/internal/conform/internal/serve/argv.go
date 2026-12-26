package serve

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type argv struct {
	descriptor *descriptor.Descriptor
}

func NewArgv(
	d *descriptor.Descriptor,
) descriptor.Argver {
	return argv{descriptor: d}
}

func (a argv) APIDialed() bool {
	delivery := a.descriptor.Runtime.API.Delivery
	return delivery == descriptor.APIDeliveryWebsocket || delivery == descriptor.APIDeliveryHTTP
}

func (a argv) APIServeArgv(templates template.Values) (
	[]string,
	bool,
) {
	return spawn.APIServeArgv(a.descriptor, templates, nil)
}
