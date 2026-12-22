package record

import "context"

type Lister[T any, K comparable] interface {
	FindAll(
		ctx context.Context,
	) (
		[]T,
		error,
	)
}
