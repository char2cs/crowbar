package roster

import "context"

type Spaces interface {
	Root(
		ctx context.Context,
		id string,
	) (
		root string,
		err error,
	)
}
