package mcp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/images"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/results"
)

const ProtocolVersion = protocol.Version

type (
	Tool  = protocol.Tool
	Image = images.Image
)

type Request struct {
	Server       string
	Version      string
	Instructions string
	Body         []byte
}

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

func Serve(
	ctx context.Context,
	request Request,
	tools ToolSet,
) (
	response []byte,
	send bool,
) {
	var req protocol.Request
	if err := json.Unmarshal(request.Body, &req); err != nil {
		return protocol.Fail(nil, protocol.CodeParseError, "invalid JSON"), true
	}
	if req.IsNotification() {
		return nil, false
	}
	return dispatch(ctx, request, req, tools), true
}

func dispatch(
	ctx context.Context,
	request Request,
	req protocol.Request,
	tools ToolSet,
) []byte {
	switch req.Method {
	case "initialize":
		return protocol.Reply(req.ID, results.Initialize(request.Server, request.Version, request.Instructions))
	case "ping":
		return protocol.Reply(req.ID, struct{}{})
	case "tools/list":
		return listTools(req, tools)
	case "tools/call":
		return callTool(ctx, req, tools)
	default:
		return protocol.Fail(req.ID, protocol.CodeMethodNotFound, "unsupported method "+req.Method)
	}
}

func listTools(
	req protocol.Request,
	tools ToolSet,
) []byte {
	var params protocol.ToolsListParams
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidParams, "invalid params")
		}
	}
	page, err := protocol.Page(tools.Tools(), params.Cursor)
	if err != nil {
		return protocol.Fail(req.ID, protocol.CodeInvalidParams, err.Error())
	}
	return protocol.Reply(req.ID, page)
}

func callTool(
	ctx context.Context,
	req protocol.Request,
	tools ToolSet,
) []byte {
	var params protocol.CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
		return protocol.Fail(req.ID, protocol.CodeInvalidParams, "params must carry a tool name")
	}
	text, attached, err := invoke(ctx, tools, params)
	if err != nil {
		return protocol.Reply(req.ID, results.ToolFailure(err.Error()))
	}
	return protocol.Reply(req.ID, results.ToolSuccess(text, attached))
}

func invoke(
	ctx context.Context,
	tools ToolSet,
	params protocol.CallToolParams,
) (
	text string,
	images []Image,
	err error,
) {
	if rich, ok := tools.(ImageToolSet); ok {
		return rich.CallWithImages(ctx, params.Name, params.Arguments)
	}
	text, err = tools.Call(ctx, params.Name, params.Arguments)
	return text, nil, err
}
