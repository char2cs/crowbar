package pending

import "context"

type Teardown interface {
	ReleaseRunner(
		runnerID string,
	)
	Abandon(
		ctx context.Context,
		askID string,
	)
}
