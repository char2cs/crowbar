package stream

import "context"

type ReadReader interface {
	Read(
		ctx context.Context,
		key string,
	) (
		snap ReadSnapshot,
		err error,
	)
}
