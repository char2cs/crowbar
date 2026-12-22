package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

type SpaceExtensions interface {
	Owners() []owned.Owner
	Act(
		ctx context.Context,
		action owned.Action,
	) error
	Remove(
		ctx context.Context,
		removal owned.Removal,
	) error
}
