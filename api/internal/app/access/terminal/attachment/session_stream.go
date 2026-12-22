package attachment

import (
	"context"

	terminalwire "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/wire"
)

type SessionStream interface {
	SessionExists(
		ctx context.Context,
		sessionID string,
	) bool
	Attach(
		ctx context.Context,
		sessionID string,
		reader terminalwire.Reader,
		writer terminalwire.Writer,
	) error
}
