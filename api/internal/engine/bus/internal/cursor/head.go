package cursor

import "context"

type Head interface {
	Head(
		ctx context.Context,
	) (
		seq int64,
		err error,
	)
}
