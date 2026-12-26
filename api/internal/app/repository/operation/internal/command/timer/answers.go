package timer

import "context"

type Answers interface {
	Expire(
		ctx context.Context,
	) (
		int64,
		error,
	)
}
