package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type serverTools struct {
	access *dispatch
	call   frame.Call
	tools  []enginemcp.Tool
}

func (t *serverTools) Tools() []enginemcp.Tool {
	return t.tools
}

func (t *serverTools) Call(
	ctx context.Context,
	name string,
	args json.RawMessage,
) (
	string,
	error,
) {
	text, _, err := t.CallWithImages(ctx, name, args)
	return text, err
}

func (t *serverTools) CallWithImages(
	ctx context.Context,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	enabled, err := t.access.runners.ToolsEnabled(ctx, t.call.Caller.ProviderID)
	if err != nil {
		return "", nil, fmt.Errorf("mcp: tools switch of %s: %w", t.call.Caller.ProviderID, err)
	}
	if !enabled {
		return "", nil, ErrToolsDisabled
	}
	if t.call.Server == toolset.CoreServer {
		return t.access.callCore(ctx, t.call, name, args)
	}
	return t.access.extensions.Call(ctx, t.call, name, args)
}

func (d *dispatch) callCore(
	ctx context.Context,
	call frame.Call,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	found, err := d.locator.Locate(ctx, call.Caller)
	if err != nil {
		return "", nil, err
	}
	return d.core.Call(ctx, found.Caller, name, args)
}
