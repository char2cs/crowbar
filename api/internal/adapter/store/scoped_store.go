package store

import "context"

type ScopedStore[T any, K comparable] interface {
	Store[T, K]
	FindAny(
		ctx context.Context,
		matches []T,
	) (
		[]T,
		error,
	)
	FindWhere(
		ctx context.Context,
		match T,
	) (
		[]T,
		error,
	)
}
