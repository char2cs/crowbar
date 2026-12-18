package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type hookParser struct {
	inbound mapping.Inbound
}

func (h hookParser) ParseHook(
	kind string,
	raw []byte,
	channel session.Channel,
) (
	canonical.Event,
	error,
) {
	return h.inbound.Parse(kind, raw, channel)
}
