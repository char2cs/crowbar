package port

import "context"

type SpaceRoots interface {
	Root(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
