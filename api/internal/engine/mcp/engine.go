package mcp

import "context"

type Engine struct {
	tools        ToolSet
	server       string
	version      string
	instructions string
}

func New(
	tools ToolSet,
	server string,
	version string,
	instructions string,
) *Engine {
	return &Engine{tools: tools, server: server, version: version, instructions: instructions}
}

func (e *Engine) Serve(
	ctx context.Context,
	body []byte,
) (
	response []byte,
	send bool,
) {
	return Serve(ctx, Request{Server: e.server, Version: e.version, Instructions: e.instructions, Body: body}, e.tools)
}
