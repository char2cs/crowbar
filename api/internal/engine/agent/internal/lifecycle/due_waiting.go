package lifecycle

import "context"

type DueWaiting interface {
	Threads(
		ctx context.Context,
	) (
		ids []string,
		err error,
	)
}
