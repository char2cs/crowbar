package mcp

import (
	"context"

	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type DispatchEngine interface {
	Serve(
		ctx context.Context,
		request enginemcp.Request,
		tools enginemcp.ToolSet,
	) (
		response []byte,
		send bool,
	)
}
