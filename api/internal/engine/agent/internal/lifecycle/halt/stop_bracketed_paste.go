package halt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type StopBracketedPaste struct {
	Terminal port.TerminalScreen
}

func NewStopBracketedPaste(
	terminal port.TerminalScreen,
) *StopBracketedPaste {
	return &StopBracketedPaste{Terminal: terminal}
}

func (s *StopBracketedPaste) BracketedPaste(
	sessionID string,
) (
	bool,
	error,
) {
	state, err := s.Terminal.ScreenState(sessionID)
	if err != nil {
		return false, err
	}
	return state.BracketedPaste, nil
}
