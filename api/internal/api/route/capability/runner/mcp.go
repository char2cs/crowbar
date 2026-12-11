package runner

import (
	"context"

	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

type MCP interface {
	Runner(
		ctx context.Context,
		req mcpaccess.DispatchRequest,
	) (
		mcpaccess.DispatchResponse,
		error,
	)
	Stream(
		ctx context.Context,
		req mcpaccess.DispatchRequest,
	) (
		<-chan []byte,
		error,
	)
}
