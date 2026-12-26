package placement

import "context"

type Tree interface {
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
