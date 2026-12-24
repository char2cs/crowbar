package blob

import "context"

type Collector interface {
	Collect(
		ctx context.Context,
		refs ...string,
	) error
}
