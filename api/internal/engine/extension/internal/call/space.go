package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	ThreadOpened(
		id thread.ID,
	)
	ThreadClosed(
		id thread.ID,
	)
	CallIn(
		ctx context.Context,
		spaceID string,
	) (
		call scope.ContextCall,
		err error,
	)
	Announce(
		ctx context.Context,
		id extension.ID,
		eventID string,
		name string,
		payload string,
	) error
}
