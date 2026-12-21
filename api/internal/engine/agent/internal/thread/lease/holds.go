package lease

import "context"

type Holds interface {
	Acquire(
		ctx context.Context,
		threadID string,
	) (
		hold Hold,
		park context.Context,
		err error,
	)
	Preempt(
		ctx context.Context,
		threadID string,
	) (
		release func(),
		err error,
	)
}
