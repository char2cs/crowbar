package store

import "context"

type StoreAtomic[T any, K comparable] interface {
	Atomically(
		ctx context.Context,
		fn func(tx StoreTx[T, K]) error,
	) error
}
