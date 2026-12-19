package frame

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type State struct {
	Screen    Cache
	Published transcript.AliasAgentTerminalWait
}
