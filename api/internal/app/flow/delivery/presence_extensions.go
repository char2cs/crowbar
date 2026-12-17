package delivery

import "context"

type PresenceExtensions interface {
	SpaceOpened(
		spaceID string,
	)
	SpaceClosed(
		ctx context.Context,
		spaceID string,
	) error
}
