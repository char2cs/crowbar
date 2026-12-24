package blob

import "context"

type Collector interface {
	Collect(
		ctx context.Context,
		ref string,
	) error
}
