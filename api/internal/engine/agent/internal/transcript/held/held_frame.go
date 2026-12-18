package held

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Frame struct {
	Runner  model.Runner
	Agent   port.HookAgent
	Ev      model.CanonicalEvent
	Raw     []byte
	Channel model.Channel
}
