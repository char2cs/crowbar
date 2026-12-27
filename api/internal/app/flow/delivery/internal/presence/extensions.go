package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Extensions interface {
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
}
