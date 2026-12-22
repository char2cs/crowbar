package viewer

import "context"

type Runs interface {
	Viewed(
		threadID string,
	)
	Unviewed(
		ctx context.Context,
		threadID string,
	)
}
