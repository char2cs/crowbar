package queue

import "context"

type Drainer interface {
	Drain(
		ctx context.Context,
	) error
	Watch(
		ctx context.Context,
	) error
}
