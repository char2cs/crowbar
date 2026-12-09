package port

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type TerminalScreen interface {
	ScreenState(
		sessionID string,
	) (
		model.ScreenState,
		error,
	)
}
