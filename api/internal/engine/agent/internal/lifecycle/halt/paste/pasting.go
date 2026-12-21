package paste

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type pasting struct {
	terminal port.TerminalScreen
}

func NewBracketed(
	terminal port.TerminalScreen,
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
