package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type terminalWaits struct {
	termwait *prompt.Termwait
}

func (t terminalWaits) TerminalWait(
	threadID string,
) terminal.Wait {
	return t.termwait.Wait(threadID)
}
