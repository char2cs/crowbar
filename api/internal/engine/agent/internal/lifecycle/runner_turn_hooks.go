package lifecycle

import "context"

type RunnerTurnHooks interface {
	Hook(
		ctx context.Context,
		runnerID string,
		providerID string,
		event string,
		raw []byte,
	) (
		reply []byte,
		ask string,
		err error,
	)
}
