package stream

import "context"

type ViewersRuns interface {
	Viewed(
		threadID string,
	)
	Unviewed(
		ctx context.Context,
		threadID string,
	)
}
