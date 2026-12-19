package tree

import "context"

type tracker interface {
	Created(
		ctx context.Context,
		path string,
	)
	Removed(
		path string,
	)
}
