package move

import (
	"context"
)

type Execute interface {
	Execute(
		ctx context.Context,
		threadID string,
	) (
		ran bool,
		err error,
	)
}
