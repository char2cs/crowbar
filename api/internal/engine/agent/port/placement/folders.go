package placement

import "context"

type Folders interface {
	Root(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
