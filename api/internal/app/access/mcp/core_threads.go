package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type CoreThreads interface {
	List(
		ctx context.Context,
		spaceID string,
	) (
		[]agent.Thread,
		error,
	)
}
