package quietwatch

import "context"

type Locks interface {
	Lock(
		ctx context.Context,
		threadID string,
	) (
		unlock func(),
		err error,
	)
}
