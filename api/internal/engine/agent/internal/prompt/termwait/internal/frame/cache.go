package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Cache struct {
	Session string
	Gen     uint64
	Text    string
	Matched terminal.Wait
	Notice  provider.TerminalNotice
}
