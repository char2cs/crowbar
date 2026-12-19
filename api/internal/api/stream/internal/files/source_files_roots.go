package files

import "context"

type Roots interface {
	Root(
		ctx context.Context,
		key string,
	) (
		root string,
		err error,
	)
}
