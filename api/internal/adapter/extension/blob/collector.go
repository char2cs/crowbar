package blob

import "context"

type collector interface {
	Collect(
		ctx context.Context,
		refs ...string,
	) error
}
