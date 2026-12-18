package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Settling interface {
	View(
		threadID string,
	) (
		view thread.LiveView,
		ok bool,
	)
	AwaitDormant(
		ctx context.Context,
		threadID string,
	) (
		runner session.Runner,
		live bool,
		err error,
	)
}
