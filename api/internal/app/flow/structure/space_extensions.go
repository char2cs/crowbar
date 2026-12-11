package structure

import "context"

type SpaceExtensions interface {
	Owners() []SpaceOwner
	Remove(
		ctx context.Context,
		removal SpaceRemoval,
	) error
}
