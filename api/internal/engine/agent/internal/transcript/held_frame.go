package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type heldFrame struct {
	runner  session.Runner
	agent   port.HookAgent
	ev      canonical.Event
	raw     []byte
	channel session.Channel
}
