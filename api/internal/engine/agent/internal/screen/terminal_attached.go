package screen

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store/runstate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
)

type terminalAttached struct {
	attached binding.Attached[*spawn.AliasDescriptor]
}

func NewTerminalAttached(
	attached binding.Attached[*spawn.AliasDescriptor],
) runstate.Terminals {
	return terminalAttached{attached: attached}
}

func (t terminalAttached) TerminalSession(
	runnerID string,
) (
	sessionID string,
	ok bool,
) {
	view, ok := t.attached.Get(runnerID)
	return view.TerminalSessionID, ok
}
