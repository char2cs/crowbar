package store

import "context"

type Reader[T any, K comparable] interface {
	FindByKey(
		ctx context.Context,
		id K,
	) (
		*T,
		error,
	)
	FindAll(
		ctx context.Context,
	) (
		[]T,
		error,
	)
}
