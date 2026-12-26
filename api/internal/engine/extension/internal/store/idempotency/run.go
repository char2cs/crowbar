package idempotency

import "context"

type Run func(
	ctx context.Context,
) (
	[]byte,
	error,
)
