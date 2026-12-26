package presence

import "context"

type Background interface {
	Run(
		parent context.Context,
		work func(ctx context.Context),
	)
	Stop()
}
