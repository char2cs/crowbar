package blob

import "context"

type collector interface {
	Collect(
		ctx context.Context,
		ref string,
	) error
}
