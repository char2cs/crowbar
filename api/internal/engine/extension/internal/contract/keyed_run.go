package contract

import "context"

type KeyedRun func(
	ctx context.Context,
) (
	[]byte,
	error,
)
