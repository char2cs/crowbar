package halt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type StopBracketedPaste interface {
	BracketedPaste(
		sessionID string,
	) (
		bool,
		error,
	)
}

type stopBracketedPaste struct {
	terminal port.TerminalScreen
}

func NewStopBracketedPaste(
	terminal port.TerminalScreen,
) StopBracketedPaste {
	return &stopBracketedPaste{terminal: terminal}
}

func (s *stopBracketedPaste) BracketedPaste(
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
