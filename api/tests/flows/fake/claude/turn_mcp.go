package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

const (
	mcpToolSeparator = "/"
	resultPreviewMax = 2000
)

func (t *turn) mcp(
	ctx context.Context,
	step sequence.Step,
	scope Scope,
) error {
	action := actionOf[toolcall.MCP](step)
	client := t.session.config.MCP
	server, tool := splitMCPTool(action.Tool)
	var err error
	if server == "" {
		server, err = client.Owner(ctx, tool)
	}
	call := ToolCall{ID: identify(toolIDPrefix), Name: mcpNamePrefix + server + mcpNameJoiner + tool, Input: Payload(action.Args), MCPServer: server, Scope: scope}
	var result json.RawMessage
	if err == nil {
		t.emit(ctx, eventPreToolUse, call.Name, t.wire().PreTool(call))
		result, err = client.Call(ctx, server, tool, action.Args)
	}
	return t.reportMCP(ctx, call, action, result, err)
}

func (t *turn) reportMCP(
	ctx context.Context,
	call ToolCall,
	action toolcall.MCP,
	result json.RawMessage,
	callErr error,
) error {
	shown := string(result)
	if callErr != nil {
		shown = callErr.Error()
	}
	t.emit(ctx, outcomeEvent(callErr), call.Name, t.outcomePayload(call, result, callErr))
	if !action.Shown() {
		return nil
	}
	answer := fmt.Sprintf("`%s` answered:\n\n```json\n%s\n```", action.Tool, truncated(shown, resultPreviewMax))
	return t.text(ctx, sequence.Step{Kind: stepkind.KindText, Action: &utter.Text{Text: answer}}, call.Scope)
}

func splitMCPTool(
	name string,
) (
	server string,
	tool string,
) {
	if prefixed, isPrefixed := strings.CutPrefix(name, mcpNamePrefix); isPrefixed {
		return splitPrefixedMCPTool(prefixed)
	}
	server, tool, qualified := strings.Cut(name, mcpToolSeparator)
	if !qualified {
		return "", name
	}
	return server, tool
}

func splitPrefixedMCPTool(
	prefixed string,
) (
	server string,
	tool string,
) {
	server, tool, joined := strings.Cut(prefixed, mcpNameJoiner)
	if !joined {
		return "", prefixed
	}
	return server, tool
}

func truncated(
	text string,
	limit int,
) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit]
}

func outcomeEvent(
	callErr error,
) string {
	if callErr != nil {
		return eventPostToolUseFailure
	}
	return eventPostToolUse
}

func (t *turn) outcomePayload(
	call ToolCall,
	result json.RawMessage,
	callErr error,
) Payload {
	if callErr != nil {
		return t.wire().ToolFailure(call, callErr.Error(), defaultToolMS)
	}
	return t.wire().PostTool(call, result, defaultToolMS)
}
