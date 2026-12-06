package hermesfake

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func (t *turn) tool(
	ctx context.Context,
	call *script.Tool,
) error {
	if call.Ask != nil {
		if err := t.ask(ctx, toolAsk(call)); err != nil {
			return err
		}
	}
	id := cmp.Or(call.ID, t.mint("tool"))
	name := t.toolName(call)
	if err := t.openStep(); err != nil {
		return err
	}
	started := map[string]any{"tool_id": id, "name": name, "args": call.Input, "context": call.Target}
	if err := t.emit(eventToolStart, started); err != nil {
		return err
	}
	if err := t.pause(ctx, call.MS); err != nil {
		return err
	}
	outcome, err := t.outcome(ctx, call)
	if err != nil {
		return err
	}
	t.opened = false
	return t.emit(eventToolComplete, completion(call, id, name, outcome))
}

func toolAsk(call *script.Tool) script.Ask {
	prompt := *call.Ask
	prompt.ToolName = cmp.Or(prompt.ToolName, call.Name)
	prompt.ToolTarget = cmp.Or(prompt.ToolTarget, call.Target)
	return prompt
}

func (t *turn) toolName(call *script.Tool) string {
	if call.MCPServer == "" {
		return call.Name
	}
	digest := sha256.Sum256([]byte(t.session.id + call.MCPServer))
	hash := hex.EncodeToString(digest[:hashBytes])
	return editorServerPrefix + call.MCPServer + "_" + hash + toolSeparator + call.MCPTool
}

func (t *turn) outcome(
	ctx context.Context,
	call *script.Tool,
) (
	text string,
	err error,
) {
	if call.MCPServer != "" {
		return t.relayText(ctx, call.MCPServer, call.MCPTool, call.Input)
	}
	return cmp.Or(call.Result, call.Error, call.Output), nil
}

func completion(
	call *script.Tool,
	id string,
	name string,
	outcome string,
) (
	payload map[string]any,
) {
	payload = map[string]any{
		"tool_id":     id,
		"name":        name,
		"args":        call.Input,
		"context":     call.Target,
		"summary":     call.Title,
		"result_text": outcome,
	}
	if raw := shellResult(call); raw != "" {
		delete(payload, "result_text")
		payload["result"] = raw
	}
	if call.Patch != "" {
		payload["inline_diff"] = call.Patch
	}
	return payload
}

func shellResult(call *script.Tool) string {
	if call.StopsShell != "" {
		return fmt.Sprintf(backgroundKilled, call.StopsShell)
	}
	if call.SpawnsShell == "" {
		return ""
	}
	raw := fmt.Sprintf(backgroundStarted, call.SpawnsShell)
	if call.ShellKind != shellKindMonitor {
		return raw
	}
	return raw[:len(raw)-1] + watchPatterns + "}"
}

func (t *turn) mcp(
	ctx context.Context,
	call *script.MCP,
) error {
	server := t.session.firstServer()
	if server == "" {
		return fmt.Errorf("mcp step %s: %w", call.Tool, ErrUnknownServer)
	}
	if !call.Shown() {
		_, err := t.relayText(ctx, server, call.Tool, call.Args)
		return err
	}
	return t.tool(ctx, &script.Tool{
		Name:    call.Tool,
		Input:   call.Args,
		ToolMCP: script.ToolMCP{MCPServer: server, MCPTool: call.Tool},
	})
}

func (t *turn) relayText(
	ctx context.Context,
	server string,
	tool string,
	arguments map[string]any,
) (
	text string,
	err error,
) {
	client, err := t.session.relay(ctx, server, t.gateway.deps.Spawn)
	if err != nil {
		return failedText(ctx, err)
	}
	names, err := client.tools(ctx)
	if err != nil {
		return failedText(ctx, err)
	}
	if !slices.Contains(names, tool) {
		return fmt.Sprintf("error: %s has no tool %s", server, tool), nil
	}
	if text, err = client.invoke(ctx, tool, arguments); err != nil {
		return failedText(ctx, err)
	}
	return text, nil
}

func failedText(
	ctx context.Context,
	err error,
) (
	text string,
	ctxErr error,
) {
	if ctxErr = ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	return "error: " + err.Error(), nil
}
