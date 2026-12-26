package idempotency

import "context"

type Store interface {
	Reserve(
		ctx context.Context,
		client string,
		key string,
	) (
		Outcome,
		error,
	)
	Complete(
		ctx context.Context,
		client string,
		key string,
		result []byte,
	) error
}
