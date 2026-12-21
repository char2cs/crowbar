package lease

import "context"

type Locker interface {
	Lock(
		ctx context.Context,
		threadID string,
	) (
		unlock func(),
		err error,
	)
}
