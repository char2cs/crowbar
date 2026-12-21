package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type conformArgv struct {
	descriptor *descriptor.Descriptor
}

func (a conformArgv) APIDialed() bool {
	delivery := a.descriptor.Runtime.API.Delivery
	return delivery == descriptor.APIDeliveryWebsocket || delivery == descriptor.APIDeliveryHTTP
}

func (a conformArgv) APIServeArgv(templates template.Values) (
	[]string,
	bool,
) {
	return spawn.APIServeArgv(a.descriptor, templates, nil)
}
