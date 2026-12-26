package command

import "context"

type Unit[T Tx] interface {
	Atomically(
		ctx context.Context,
		fn func(tx T) error,
	) error
}
