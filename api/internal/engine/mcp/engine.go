package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/dispatch"
)

type Engine struct {
	version string
}

func (e *Engine) Serve(
	ctx context.Context,
	request Request,
	tools ToolSet,
) (
	response []byte,
	send bool,
) {
	identity := dispatch.Identity{Server: request.Server, Version: e.version, Instructions: request.Instructions}
	return dispatch.Serve(ctx, identity, request.Body, tools)
}
