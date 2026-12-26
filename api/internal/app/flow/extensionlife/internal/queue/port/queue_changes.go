package port

import "context"

type QueueChanges interface {
	Arrivals(
		ctx context.Context,
		dir string,
	) (
		signals <-chan struct{},
		err error,
	)
}
