package lifecycle

import "context"

type DueExecutor interface {
	Execute(
		ctx context.Context,
		threadID string,
	) (
		ran bool,
		err error,
	)
}
