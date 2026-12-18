package phase

import "context"

type Snapshots interface {
	Touch(
		ctx context.Context,
		threadID string,
	)
}
