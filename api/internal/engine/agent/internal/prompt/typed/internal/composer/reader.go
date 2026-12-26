package composer

import (
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Reader interface {
	Screen(
		sessionID string,
	) (
		modelterminal.ScreenState,
		error,
	)
}
