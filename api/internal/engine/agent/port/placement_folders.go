package port

import "context"

type PlacementFolders interface {
	Root(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
