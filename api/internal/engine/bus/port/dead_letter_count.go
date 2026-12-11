package port

import "context"

type DeadLetterCount interface {
	Count(
		ctx context.Context,
	) (
		count int,
		err error,
	)
}
