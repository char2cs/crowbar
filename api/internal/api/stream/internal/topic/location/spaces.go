package location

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
