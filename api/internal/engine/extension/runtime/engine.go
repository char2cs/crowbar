package runtime

import "context"

type Engine interface {
	Runtime
	Close(ctx context.Context) (err error)
	CacheEntries() (
		count int,
		err error,
	)
}
