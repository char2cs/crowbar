package paste

import (
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type pasting struct {
	terminal terminalport.ScreenReader
}

func NewBracketed(
	terminal terminalport.ScreenReader,
) Bracketed {
	return &pasting{terminal: terminal}
}

func (s *pasting) BracketedPaste(
	sessionID string,
) (
	bool,
	error,
) {
	state, err := s.terminal.ScreenState(sessionID)
	if err != nil {
		return false, err
	}
	return state.BracketedPaste, nil
}
