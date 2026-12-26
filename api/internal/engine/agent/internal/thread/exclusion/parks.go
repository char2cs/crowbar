package exclusion

import "context"

type Parks interface {
	Open(
		ctx context.Context,
		threadID string,
	) (
		park context.Context,
		closePark func(),
	)
	Preempt(
		threadID string,
	) (
		release func(),
	)
	Err(
		park context.Context,
		err error,
	) error
}
