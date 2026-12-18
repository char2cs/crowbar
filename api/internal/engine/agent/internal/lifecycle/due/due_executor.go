package due

import (
	"context"
)

type Executor interface {
	Execute(
		ctx context.Context,
		threadID string,
	) (
		ran bool,
		err error,
	)
}
