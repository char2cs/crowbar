package supplier

import (
	"context"
)

type ThreadContexts interface {
	Context(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
