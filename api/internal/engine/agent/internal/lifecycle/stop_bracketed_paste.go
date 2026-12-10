package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/port"

type StopBracketedPaste struct {
	terminal port.TerminalScreen
}

func NewStopBracketedPaste(
	terminal port.TerminalScreen,
) *StopBracketedPaste {
	return &StopBracketedPaste{terminal: terminal}
}

func (s *StopBracketedPaste) BracketedPaste(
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
