package partition

import "context"

type Sink[E any] interface {
	Dead(
		ctx context.Context,
		key Key,
		event E,
	) error
}
