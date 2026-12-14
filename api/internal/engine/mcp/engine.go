package mcp

import "context"

type Engine struct {
	version string
}

func New(
	version string,
) *Engine {
	return &Engine{version: version}
}

func (e *Engine) Serve(
	ctx context.Context,
	request Request,
	tools ToolSet,
) (
	response []byte,
	send bool,
) {
	request.Version = e.version
	return Serve(ctx, request, tools)
}
