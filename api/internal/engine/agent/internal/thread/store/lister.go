package store

import "context"

type lister interface {
	AggregateIDs(
		ctx context.Context,
	) (
		[]string,
		error,
	)
}
