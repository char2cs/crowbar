package play

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/toolcall"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

func MCP(
	ctx context.Context,
	t *turn.Turn,
	call *toolcall.MCP,
) error {
	server, tool, err := target(ctx, t, call)
	if err != nil {
		return err
	}
	item := &toolcall.Tool{Name: tool, Input: call.Args, ToolMCP: toolcall.ToolMCP{MCPServer: server, MCPTool: tool}}
	id := t.NewID()
	if err = t.ItemStarted(turn.ToolItem(item, id, wire.StatusInProgress)); err != nil {
		return err
	}
	status := invoke(ctx, t, item)
	if err = t.ItemCompleted(turn.ToolItem(item, id, status)); err != nil || !call.Shown() {
		return err
	}
	return Text(ctx, t, &utter.Text{Text: call.Answer(item.Result + item.Error)})
}

func target(
	ctx context.Context,
	t *turn.Turn,
	call *toolcall.MCP,
) (
	server string,
	tool string,
	err error,
) {
	server, tool = call.Target()
	if server != "" {
		return server, tool, nil
	}
	server, err = t.Env.Tools.Owner(ctx, tool)
	return server, tool, err
}

func invoke(
	ctx context.Context,
	t *turn.Turn,
	item *toolcall.Tool,
) (
	status string,
) {
	result, err := t.Env.Tools.Call(ctx, item.MCPServer, item.MCPTool, item.Input)
	if err != nil {
		item.Error = err.Error()
		return wire.StatusFailed
	}
	var answer struct {
		IsError bool `json:"isError"`
	}
	if json.Unmarshal(result, &answer) == nil && answer.IsError {
		item.Error = string(result)
		return wire.StatusFailed
	}
	item.Result = string(result)
	return wire.StatusCompleted
}
