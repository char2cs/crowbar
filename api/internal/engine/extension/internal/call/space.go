package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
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
		call contract.ContextCall,
		err error,
	)
}
