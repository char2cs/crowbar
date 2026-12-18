package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type termwaitScreenCache struct {
	session string
	gen     uint64
	text    string
	matched transcript.AliasAgentTerminalWait
	notice  terminal.Notice
}
