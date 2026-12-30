package launcher

import "context"

type Placement interface {
	ThreadPlace(
		ctx context.Context,
		threadID string,
	) (
		place Place,
		err error,
	)
	RowPlace(
		ctx context.Context,
		folderID string,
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
