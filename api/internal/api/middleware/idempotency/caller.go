package idempotency

import "context"

type Caller func(
	ctx context.Context,
) (
	client string,
	ok bool,
)
