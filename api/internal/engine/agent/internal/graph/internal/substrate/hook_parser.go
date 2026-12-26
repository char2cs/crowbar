package substrate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

type hookParser struct {
	inbound mapping.Inbound
}

func (h hookParser) ParseHook(
	kind string,
	raw []byte,
	channel model.Channel,
) (
	canonical.Event,
	error,
) {
	return h.inbound.Parse(kind, raw, channel)
}
