package runstate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Waits interface {
	TerminalWait(
		threadID string,
	) transcript.AliasAgentTerminalWait
}
