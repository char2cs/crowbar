package spawnarg

import "context"

type Acquire func(
	ctx context.Context,
) (
	release func(),
	err error,
)
