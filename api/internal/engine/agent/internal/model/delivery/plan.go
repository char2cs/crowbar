package delivery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type Plan[D any] struct {
	Provider     string
	Descriptor   D
	Outgoing     model.Runner
	Selection    *selection.Chat
	Steps        []spawn.Step
	Launch       SessionLaunch
	Conversation string
	Resuming     bool
}
