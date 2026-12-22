package terminal

import (
	"context"

	wire "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/wire"
)

type SessionStream interface {
	SessionExists(
		ctx context.Context,
		sessionID string,
	) bool
	Attach(
		ctx context.Context,
		sessionID string,
		reader wire.Reader,
		writer wire.Writer,
	) error
}
