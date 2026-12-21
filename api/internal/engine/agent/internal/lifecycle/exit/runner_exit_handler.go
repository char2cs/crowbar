package exit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
)

type RunnerExitHandler interface {
	Reconcile(
		ctx context.Context,
		runnerID string,
	) string

	EndUnheld(
		ctx context.Context,
		runnerID string,
	)
	OnExit(
		home string,
		runnerID string,
		tmpDir string,
		watch runlive.ResumeWatch,
	) func(code int, screen string)
}
