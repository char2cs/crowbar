package session

import "context"

type Sessions interface {
	Resume(
		ctx context.Context,
		id string,
	) (
		runnerID string,
		err error,
	)
	Switch(
		ctx context.Context,
		req SwitchRequest,
	) (
		runnerID string,
		err error,
	)
	Compact(
		ctx context.Context,
		id string,
	) error
}
