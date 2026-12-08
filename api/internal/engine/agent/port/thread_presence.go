package port

import "context"

type ThreadPresence interface {
	Present(
		ctx context.Context,
		threadID string,
	) (
		bool,
		error,
	)
}
