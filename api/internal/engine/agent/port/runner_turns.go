package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type RunnerTurns interface {
	TurnRunner(
		runnerID string,
		open func(session.Runner) error,
	) (
		opened bool,
		err error,
	)
	HandleSessionStart(
		ctx context.Context,
		runner session.Runner,
		event canonical.Event,
	) error
}
