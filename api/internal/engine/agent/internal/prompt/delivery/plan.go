package delivery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

type Plan struct {
	Provider     string
	Descriptor   *mapping.AliasDescriptor
	Outgoing     session.Runner
	Selection    *selection.Chat
	Steps        []spawn.Step
	Launch       launch.SessionLaunch
	Conversation string
	Resuming     bool
}
