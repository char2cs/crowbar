package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type RunnerLookup interface {
	RunnerByID(
		runnerID string,
	) (
		model.Runner,
		bool,
	)
	RecordedRunner(
		ctx context.Context,
		runnerID string,
	) (
		runner model.Runner,
		ok bool,
		err error,
	)
}
