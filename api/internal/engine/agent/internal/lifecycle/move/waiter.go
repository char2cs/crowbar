package move

import (
	"context"
)

type Waiter interface {
	Threads(
		ctx context.Context,
	) (
		ids []string,
		err error,
	)
}
