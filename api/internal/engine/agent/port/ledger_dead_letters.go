package port

import "context"

type LedgerDeadLetters interface {
	DeadLetter(
		ctx context.Context,
		letter DeadLetter,
	) error
	DeadLetterCount(
		ctx context.Context,
		reasons ...string,
	) (
		int,
		error,
	)
}
