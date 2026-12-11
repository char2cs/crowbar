package stream

import "context"

type SourceOperationsHead interface {
	Head(
		ctx context.Context,
	) (
		cursor ReadCursor,
		err error,
	)
}
