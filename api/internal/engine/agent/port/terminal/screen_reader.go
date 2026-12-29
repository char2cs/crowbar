package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type ScreenReader interface {
	ScreenState(
		sessionID string,
	) (
		terminal.ScreenState,
		error,
	)
	AwaitScreen(
		ctx context.Context,
		sessionID string,
		ready func(terminal.ScreenState) bool,
	) error
	Screen(
		sessionID string,
		since uint64,
	) (
		text string,
		gen uint64,
		changed bool,
	)
}
