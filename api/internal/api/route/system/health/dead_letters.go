package health

import "context"

type DeadLetters interface {
	DeadLetterCount(ctx context.Context) (int, error)
}
