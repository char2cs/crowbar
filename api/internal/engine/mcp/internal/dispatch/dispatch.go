package dispatch

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/image"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/listing"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/result"
)

type Identity struct {
	Server       string
	Version      string
	Instructions string
}

type ToolSet interface {
	Tools() []listing.Tool
	Call(ctx context.Context, name string, args json.RawMessage) (string, error)
}

type imageToolSet interface {
	ToolSet
	CallWithImages(ctx context.Context, name string, args json.RawMessage) (string, []image.Image, error)
}

func Serve(
	ctx context.Context,
	identity Identity,
	body []byte,
	tools ToolSet,
) (
	response []byte,
	send bool,
) {
	var req protocol.Request
	if err := json.Unmarshal(body, &req); err != nil {
		return protocol.Fail(nil, protocol.CodeParseError, "invalid JSON"), true
	}
	if req.IsNotification() {
		return nil, false
	}
	return dispatch(ctx, identity, req, tools), true
}

func dispatch(
	ctx context.Context,
	identity Identity,
	req protocol.Request,
	tools ToolSet,
) []byte {
	switch req.Method {
	case "initialize":
		return protocol.Reply(req.ID, result.Initialize(identity.Server, identity.Version, identity.Instructions))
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
	var params listing.Params
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidParams, "invalid params")
		}
	}
	page, err := listing.Page(tools.Tools(), params.Cursor)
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
	var params call.Params
	if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
		return protocol.Fail(req.ID, protocol.CodeInvalidParams, "params must carry a tool name")
	}
	text, attached, err := invoke(ctx, tools, params)
	if err != nil {
		return protocol.Reply(req.ID, result.ToolFailure(err.Error()))
	}
	return protocol.Reply(req.ID, result.ToolSuccess(text, attached))
}

func invoke(
	ctx context.Context,
	tools ToolSet,
	params call.Params,
) (
	text string,
	images []image.Image,
	err error,
) {
	if rich, ok := tools.(imageToolSet); ok {
		return rich.CallWithImages(ctx, params.Name, params.Arguments)
	}
	text, err = tools.Call(ctx, params.Name, params.Arguments)
	return text, nil, err
}
