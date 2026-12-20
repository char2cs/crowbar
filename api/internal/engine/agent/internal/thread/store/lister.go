package store

import "context"

type recordAggregateLister interface {
	AggregateIDs(
		ctx context.Context,
	) (
		[]string,
		error,
	)
}
