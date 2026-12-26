package composer

import (
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type reading struct {
	terminal terminalport.ScreenReader
}

func NewReader(
	terminal terminalport.ScreenReader,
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
