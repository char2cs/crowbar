package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type DispatchServers interface {
	Tools(
		ctx context.Context,
		providerID string,
		server string,
	) (
		[]mcp.Tool,
		error,
	)
}
