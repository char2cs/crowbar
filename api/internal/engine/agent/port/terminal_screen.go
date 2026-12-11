package port

import "github.com/char2cs/crowbar/api/internal/domain"

type TerminalScreen interface {
	ScreenState(
		sessionID string,
	) (
		domain.TerminalScreenState,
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
