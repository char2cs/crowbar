package refcount

import "context"

type Resource interface {
	Start(
		ctx context.Context,
		key string,
	) error
	Stop(
		ctx context.Context,
		key string,
	)
}
