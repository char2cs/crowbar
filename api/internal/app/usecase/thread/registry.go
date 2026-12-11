package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Registry interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
	List(
		ctx context.Context,
		spaceID string,
	) (
		[]agent.Thread,
		error,
	)
}
