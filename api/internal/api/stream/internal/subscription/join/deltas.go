package join

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Deltas interface {
	Deltas(
		ctx context.Context,
		scope subscription.Scope,
		fact event.Fact,
	) (
		deltas []topic.Delta,
		err error,
	)
}
