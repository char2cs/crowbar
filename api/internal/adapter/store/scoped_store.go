package store

import "context"

type ScopedStore[T any, K comparable] interface {
	Store[T, K]
	FindWhere(
		ctx context.Context,
		match T,
	) (
		[]T,
		error,
	)
}
