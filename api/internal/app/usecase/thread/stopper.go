package thread

import "context"

type Stopper interface {
	Stop(
		ctx context.Context,
		threadID string,
	) error
	Kill(
		ctx context.Context,
		threadID string,
	) error
	StopShell(
		ctx context.Context,
		threadID string,
		shellID string,
	) error
}
