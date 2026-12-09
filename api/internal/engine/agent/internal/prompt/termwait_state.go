package prompt

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type termwaitState struct {
	screen    termwaitScreenCache
	published transcript.AliasAgentTerminalWait
}
