package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Cache struct {
	Session string
	Gen     uint64
	Text    string
	Matched transcript.AliasAgentTerminalWait
	Notice  terminal.Notice
}
