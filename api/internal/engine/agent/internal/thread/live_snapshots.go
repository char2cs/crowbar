package thread

import "context"

type LiveSnapshots interface {
	Touch(
		ctx context.Context,
		threadID string,
	)
}
