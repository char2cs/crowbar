package store

import "context"

type Atomic[T any] interface {
	Atomically(
		ctx context.Context,
		fn func(tx Tx[T]) error,
	) error
}
