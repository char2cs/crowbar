package terminal

import "context"

type StoreAtomic[T any] interface {
	Atomically(
		ctx context.Context,
		fn func(tx StoreTx[T]) error,
	) error
}
