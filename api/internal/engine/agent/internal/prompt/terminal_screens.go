package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type TerminalScreens struct {
	terminal port.TerminalScreen
}

func NewTerminalScreens(
	terminal port.TerminalScreen,
) *TerminalScreens {
	return &TerminalScreens{terminal: terminal}
}

func (t *TerminalScreens) Screen(
	sessionID string,
) (
	Screen,
	error,
) {
	return t.terminal.ScreenState(sessionID)
}
