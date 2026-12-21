package interopport

import "context"

type InteropOrdinals interface {
	NextOrdinal(
		ctx context.Context,
	) (
		ordinal int,
	)
}
