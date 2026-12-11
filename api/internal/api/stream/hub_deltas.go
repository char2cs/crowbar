package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type HubDeltas interface {
	Deltas(
		ctx context.Context,
		scope Scope,
		fact event.Fact,
	) (
		deltas []ReadDelta,
		err error,
	)
}
