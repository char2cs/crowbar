package port

import "context"

type PlacementOwner interface {
	Owner(
		ctx context.Context,
		folderID string,
	) (
		string,
		error,
	)
}
