package composer

import (
	"context"

	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Reader interface {
	Screen(
		sessionID string,
	) (
		modelterminal.ScreenState,
		error,
	)
	Await(
		ctx context.Context,
		sessionID string,
		ready func(modelterminal.ScreenState) bool,
	) error
}
