package guard

import "context"

type Admission interface {
	RequireIdle(
		ctx context.Context,
		threadID string,
		runnerID string,
	) error
	RequireAccepting(
		ctx context.Context,
		threadID string,
	) error
	RequireNotBusy(
		ctx context.Context,
		threadID string,
	) error
}
