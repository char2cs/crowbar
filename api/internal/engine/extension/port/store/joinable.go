package store

import "context"

type Joinable[T any, K comparable] interface {
	AtomicallyWithin(
		ctx context.Context,
		native any,
		fn func(tx Tx[T, K]) error,
	) error
}
