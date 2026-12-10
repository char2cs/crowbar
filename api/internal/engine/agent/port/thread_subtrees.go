package port

import "context"

type ThreadSubtrees interface {
	Subtree(
		ctx context.Context,
		threadID string,
	) (
		[]string,
		error,
	)
}
