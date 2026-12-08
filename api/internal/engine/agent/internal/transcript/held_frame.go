package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type heldFrame struct {
	runner  model.Runner
	agent   port.HookAgent
	ev      model.CanonicalEvent
	raw     []byte
	channel model.Channel
}
