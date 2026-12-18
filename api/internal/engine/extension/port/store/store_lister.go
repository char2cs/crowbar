package store

import "context"

type StoreLister[T any, K comparable] interface {
	FindAll(
		ctx context.Context,
	) (
		[]T,
		error,
	)
}
