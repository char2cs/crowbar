package surface

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

type Screens interface {
	Screen(
		sessionID string,
	) (
		terminal.ScreenState,
		error,
	)
}
