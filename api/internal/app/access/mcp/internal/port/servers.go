package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Servers interface {
	Tools(
		ctx context.Context,
		providerID string,
		server string,
	) (
		[]mcp.Tool,
		error,
	)
}
