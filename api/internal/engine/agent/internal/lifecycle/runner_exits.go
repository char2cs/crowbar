package lifecycle

import "context"

type RunnerExits interface {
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
		watch ResumeWatch,
	) func(code int, screen string)
}
