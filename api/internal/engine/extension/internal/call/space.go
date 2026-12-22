package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

type Space interface {
	SpaceOpened(
		spaceID string,
	)
	SpaceClosed(
		ctx context.Context,
		spaceID string,
	) error
	CallIn(
		ctx context.Context,
		spaceID string,
	) (
		call scope.ContextCall,
		err error,
	)
}
