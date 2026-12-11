package relay

import (
	"context"

	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

type Access interface {
	Relay(
		ctx context.Context,
		req mcpaccess.DispatchRequest,
	) (
		mcpaccess.DispatchResponse,
		error,
	)
}
