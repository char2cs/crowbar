package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type SessionStream interface {
	SessionExists(
		ctx context.Context,
		sessionID string,
	) bool
	Attach(
		ctx context.Context,
		sessionID string,
		reader workbench.InputReader,
		writer workbench.OutputWriter,
	) error
}
