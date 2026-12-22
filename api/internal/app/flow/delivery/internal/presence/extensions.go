package presence

import "context"

type Extensions interface {
	SpaceOpened(
		spaceID string,
	)
	SpaceClosed(
		ctx context.Context,
		spaceID string,
	) error
}
