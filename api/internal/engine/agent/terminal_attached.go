package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
)

type terminalAttached struct {
	attached binding.Attached[*spawn.AliasDescriptor]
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
