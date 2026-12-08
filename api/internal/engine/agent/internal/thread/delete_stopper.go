package thread

import "context"

type DeleteStopper interface {
	Stop(
		ctx context.Context,
		threadID string,
	) error
}
