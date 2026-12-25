package input

import "context"

const FirstAttempt = 1

type Attempts interface {
	During(
		ctx context.Context,
		id string,
		attempt int,
		act func() error,
	) error
}
