package terminal

import "context"

type StoreWriter[T any] interface {
	Save(
		ctx context.Context,
		item T,
	) error
	Delete(
		ctx context.Context,
		id string,
	) error
}
