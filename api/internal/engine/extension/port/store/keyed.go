package store

import "context"

type Keyed[T any, K comparable] interface {
	FindByKey(
		ctx context.Context,
		id K,
	) (
		*T,
		error,
	)
	Save(
		ctx context.Context,
		item T,
	) error
	Delete(
		ctx context.Context,
		id K,
	) error
}
