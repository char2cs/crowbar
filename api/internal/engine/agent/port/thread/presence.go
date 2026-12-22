package thread

import "context"

type Presence interface {
	Present(
		ctx context.Context,
		threadID string,
	) (
		bool,
		error,
	)
}
