package paste

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type stopPasting struct {
	terminal port.TerminalScreen
}

func NewBracketed(
	terminal port.TerminalScreen,
) Bracketed {
	return &stopPasting{terminal: terminal}
}

func (s *stopPasting) BracketedPaste(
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
