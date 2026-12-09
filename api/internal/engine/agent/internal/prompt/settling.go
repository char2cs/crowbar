package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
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
		runner model.Runner,
		live bool,
		err error,
	)
}
