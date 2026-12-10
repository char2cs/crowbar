package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type BootPlaceThreads interface {
	List(
		ctx context.Context,
		spaceID string,
	) (
		[]agent.Thread,
		error,
	)
}
