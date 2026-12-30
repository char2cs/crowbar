package quietwatch

import "context"

type Tasks interface {
	Run(
		parent context.Context,
		work func(ctx context.Context),
	)
}
