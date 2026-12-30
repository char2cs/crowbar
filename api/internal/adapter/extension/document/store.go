package document

import (
	"context"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
)

type Store[T any, K ~string] interface {
	Native() any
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
	Save(
		ctx context.Context,
		item T,
	) error
	Delete(
		ctx context.Context,
		id K,
	) error
	Atomically(
		ctx context.Context,
		fn func(tx adapterstore.Tx[T, K]) error,
	) error
	AtomicallyWithin(
		ctx context.Context,
		native any,
		fn func(tx adapterstore.Tx[T, K]) error,
	) error
}
