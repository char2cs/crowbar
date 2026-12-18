package refcount

import "context"

type RefcountResource interface {
	Start(
		ctx context.Context,
		key string,
	) error
	Stop(
		ctx context.Context,
		key string,
	)
}
