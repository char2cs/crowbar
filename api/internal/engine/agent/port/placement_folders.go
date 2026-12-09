package port

import "context"

type PlacementFolders interface {
	Declares(
		ctx context.Context,
		folderID string,
	) (
		bool,
		error,
	)
	Root(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
