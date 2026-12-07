package folder

import (
	"context"
)

type Allocation interface {
	Allocate(
		ctx context.Context,
		space string,
		extension string,
		hint string,
		key string,
	) (
		string,
		error,
	)
	RegisterAllocation(
		ctx context.Context,
		space string,
		extension string,
		path string,
	) error
	Allocated(
		ctx context.Context,
		space string,
		extension string,
		path string,
	) (
		bool,
		error,
	)
}
