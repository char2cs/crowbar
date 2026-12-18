package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type terminalWaits struct {
	termwait *prompt.Termwait
}

func (t terminalWaits) TerminalWait(
	threadID string,
) domain.AgentTerminalWait {
	return t.termwait.Wait(threadID)
}
