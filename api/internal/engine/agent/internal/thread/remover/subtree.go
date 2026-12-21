package remover

import "context"

type Subtree interface {
	Subtree(
		ctx context.Context,
		threadID string,
	) (
		[]string,
		error,
	)
}
