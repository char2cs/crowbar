package structure

import "context"

type SpaceExtensions interface {
	Owners() []SpaceOwner
	Act(
		ctx context.Context,
		action SpaceAction,
	) error
	Remove(
		ctx context.Context,
		removal SpaceRemoval,
	) error
}
