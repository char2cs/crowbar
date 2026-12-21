package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

type RunnerTurns interface {
	TurnRunner(
		runnerID string,
		open func(model.Runner) error,
	) (
		opened bool,
		err error,
	)
	HandleSessionStart(
		ctx context.Context,
		runner model.Runner,
		event canonical.Event,
	) error
}
