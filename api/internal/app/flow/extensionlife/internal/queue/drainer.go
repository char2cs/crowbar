package queue

import "context"

type Drainer interface {
	Drain(
		ctx context.Context,
	) error
	Open(
		ctx context.Context,
	) (
		follow func(report func(error)),
	)
}
