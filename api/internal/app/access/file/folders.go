package file

import "context"

type Folders interface {
	Place(
		ctx context.Context,
		threadID string,
	) (
		place Place,
		err error,
	)
	SpacePlace(
		ctx context.Context,
		space string,
	) (
		place Place,
		err error,
	)
	IgnoreSources(
		ctx context.Context,
		space string,
	) (
		sources []Source,
		err error,
	)
}
