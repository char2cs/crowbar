package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type SpaceThreads interface {
	List(
		ctx context.Context,
		space string,
	) (
		[]agent.Thread,
		error,
	)
	Stop(
		ctx context.Context,
		id string,
	) error
	Delete(
		ctx context.Context,
		id string,
	) (
		[]string,
		error,
	)
}
