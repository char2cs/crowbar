package prompt

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type termwaitChange struct {
	threadID string
	wait     transcript.AliasAgentTerminalWait
}
