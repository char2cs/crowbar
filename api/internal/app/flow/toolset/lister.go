package toolset

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Lister interface {
	Names(
		ctx context.Context,
		runnerID string,
		providerID string,
	) (
		names []string,
		err error,
	)
	Tools(
		ctx context.Context,
		providerID string,
		server string,
	) (
		[]mcp.Tool,
		error,
	)
}
