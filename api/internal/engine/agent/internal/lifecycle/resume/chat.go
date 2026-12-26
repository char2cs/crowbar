package resume

import (
	"context"
)

type Chat interface {
	Resume(
		ctx context.Context,
		threadID string,
	) (
		runnerID string,
		err error,
	)
}
