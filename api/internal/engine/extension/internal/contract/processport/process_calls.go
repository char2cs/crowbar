package processport

import "context"

type ProcessCalls interface {
	HoldOpen(
		ctx context.Context,
	) (
		release func(),
	)
}
