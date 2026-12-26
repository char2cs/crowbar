package record

import "context"

type Atomic[T any, K comparable] interface {
	Atomically(
		ctx context.Context,
		fn func(tx Tx[T, K]) error,
	) error
}
