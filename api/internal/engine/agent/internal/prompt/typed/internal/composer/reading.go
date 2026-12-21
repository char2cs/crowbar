package composer

import (
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type reading struct {
	terminal port.TerminalScreen
}

func NewReader(
	terminal port.TerminalScreen,
) Reader {
	return &reading{terminal: terminal}
}

func (r *reading) Screen(
	sessionID string,
) (
	modelterminal.ScreenState,
	error,
) {
	return r.terminal.ScreenState(sessionID)
}
