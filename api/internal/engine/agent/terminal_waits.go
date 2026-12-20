package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	modeltermwait "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
)

type terminalWaits struct {
	termwait *modeltermwait.Watcher
}

func (t terminalWaits) TerminalWait(
	threadID string,
) terminal.Wait {
	return t.termwait.Wait(threadID)
}
