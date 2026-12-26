package deadletter

import "context"

type Store interface {
	DeadLetter(
		ctx context.Context,
		letter Letter,
	) error
	DeadLetterCount(
		ctx context.Context,
		reasons ...string,
	) (
		int,
		error,
	)
}
