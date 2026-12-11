package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Reads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		thread agent.Thread,
		err error,
	)
	List(
		ctx context.Context,
		spaceID string,
	) (
		threads []agent.Thread,
		err error,
	)
	Snapshot(
		ctx context.Context,
		id string,
	) (
		snapshot agent.ThreadSnapshot,
		err error,
	)
}
