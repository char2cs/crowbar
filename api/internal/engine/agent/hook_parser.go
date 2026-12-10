package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type hookParser struct {
	inbound mapping.Inbound
}

func (h hookParser) ParseHook(
	kind string,
	raw []byte,
	channel model.Channel,
) (
	model.CanonicalEvent,
	error,
) {
	return h.inbound.Parse(kind, raw, channel)
}
