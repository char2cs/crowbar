package terminal

import "context"

type StoreFinder[T any] interface {
	FindByKey(
		ctx context.Context,
		id string,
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
