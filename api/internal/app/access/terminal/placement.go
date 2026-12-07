package terminal

import "context"

type Placement interface {
	ThreadPlace(
		ctx context.Context,
		threadID string,
	) (
		place Place,
		err error,
	)
	SpaceRoot(
		ctx context.Context,
		spaceID string,
	) (
		root string,
		err error,
	)
}
