package port

import "context"

type PlacementTree interface {
	Subtree(
		ctx context.Context,
		threadID string,
	) (
		[]string,
		error,
	)
	Ancestors(
		ctx context.Context,
		threadID string,
	) (
		[]string,
		error,
	)
}
