package finish

import "context"

type Finish interface {
	Owed(
		ctx context.Context,
		threadID string,
	) bool
	Await(
		ctx context.Context,
		threadID string,
	) error
}
