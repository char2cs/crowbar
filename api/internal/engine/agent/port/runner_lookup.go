package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type RunnerLookup interface {
	RunnerByID(
		runnerID string,
	) (
		session.Runner,
		bool,
	)
	RecordedRunner(
		ctx context.Context,
		runnerID string,
	) (
		runner session.Runner,
		ok bool,
		err error,
	)
}
