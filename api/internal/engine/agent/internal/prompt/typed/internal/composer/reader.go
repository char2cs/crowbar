package composer

import (
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Reader struct {
	terminal port.TerminalScreen
}

func NewReader(
	terminal port.TerminalScreen,
) *Reader {
	return &Reader{terminal: terminal}
}

func (r *Reader) Screen(
	sessionID string,
) (
	modelterminal.ScreenState,
	error,
) {
	return r.terminal.ScreenState(sessionID)
}
