package thread

import "context"

type CreateRoots interface {
	Root(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
