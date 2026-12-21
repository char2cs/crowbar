package move

import (
	"context"
)

type MoveWaiting interface {
	Threads(
		ctx context.Context,
	) (
		ids []string,
		err error,
	)
}
