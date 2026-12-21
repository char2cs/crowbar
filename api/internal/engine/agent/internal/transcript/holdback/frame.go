package holdback

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Frame struct {
	Runner  model.Runner
	Agent   port.HookAgent
	Ev      canonical.Event
	Raw     []byte
	Channel model.Channel
}
