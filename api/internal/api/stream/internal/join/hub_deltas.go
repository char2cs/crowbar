package join

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type HubDeltas interface {
	Deltas(
		ctx context.Context,
		scope scope.Scope,
		fact event.Fact,
	) (
		deltas []read.ReadDelta,
		err error,
	)
}
