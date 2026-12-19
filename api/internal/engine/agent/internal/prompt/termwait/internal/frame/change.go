package frame

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type Change struct {
	ThreadID string
	Wait     transcript.AliasAgentTerminalWait
}
