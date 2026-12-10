package port

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type TerminalScreen interface {
	ScreenState(
		sessionID string,
	) (
		model.ScreenState,
		error,
	)
	Screen(
		sessionID string,
		since uint64,
	) (
		text string,
		gen uint64,
		changed bool,
	)
}
