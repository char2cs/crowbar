package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type terminalWaits struct {
	termwait *prompt.Termwait
}

func (t terminalWaits) TerminalWait(
	threadID string,
) transcript.AliasAgentTerminalWait {
	return t.termwait.Wait(threadID)
}
