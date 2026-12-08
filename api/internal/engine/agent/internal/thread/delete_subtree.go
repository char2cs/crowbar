package thread

import "context"

type DeleteSubtree interface {
	Subtree(
		ctx context.Context,
		threadID string,
	) (
		[]string,
		error,
	)
}
