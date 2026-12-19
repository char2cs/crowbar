package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type terminalWaits struct {
	termwait *termwait.Watcher
}

func (t terminalWaits) TerminalWait(
	threadID string,
) transcript.AliasAgentTerminalWait {
	return t.termwait.Wait(threadID)
}
