package session

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/toolcall"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

const (
	toolIDPrefix    = "toolu_"
	defaultToolMS   = 40
	defaultFailure  = "failed"
	deniedNotice    = "  denied before running"
	retryDeliveries = 2
)

func (t *turn) tool(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[toolcall.Tool](step)
	call := toolCallOf(action, scope)
	t.screen().Line(fmt.Sprintf("* %s %s", action.Name, action.Target))
	if t.emit(ctx, wire.EventPreToolUse, call.Name, t.wire().PreTool(call)).DeniesTool() {
		t.screen().Line(deniedNotice)
		return nil
	}
	if action.Ask != nil && t.permission(ctx, call, *action.Ask).DeniesPermission() {
		return nil
	}
	if err := t.writeEdit(action); err != nil {
		return err
	}
	t.finishTool(ctx, call, action)
	return nil
}

func toolCallOf(
	action toolcall.Tool,
	scope payload.Scope,
) payload.ToolCall {
	return payload.ToolCall{
		ID:        orIdentity(action.ID, toolIDPrefix),
		Name:      payload.ToolName(action),
		Input:     payload.ToolInput(action),
		MCPServer: action.MCPServer,
		Scope:     scope,
	}
}

func (t *turn) retry(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[sequence.Retry](step)
	call := toolCallOf(action.Tool, scope)
	t.screen().Line(fmt.Sprintf("* %s %s", action.Name, action.Target))
	released := make(chan hook.Answer, retryDeliveries)
	for range retryDeliveries {
		go func() {
			t.emit(ctx, wire.EventPreToolUse, call.Name, t.wire().PreTool(call))
			released <- t.permission(ctx, call, *action.Ask)
		}()
	}
	<-released
	err := t.play(ctx, action.After, scope)
	if answer := <-released; answer.DeniesPermission() {
		return err
	}
	t.finishTool(ctx, call, action.Tool)
	return err
}

func (t *turn) finishTool(
	ctx context.Context,
	call payload.ToolCall,
	action toolcall.Tool,
) {
	t.screen().Print(action.OutputStream)
	duration := orDefault(action.MS, defaultToolMS)
	t.pause(ctx, duration)
	switch action.Status {
	case payload.StatusOpen:
	case payload.StatusFail:
		t.emit(ctx, wire.EventPostToolUseFailure, call.Name, t.wire().ToolFailure(call, orText(action.Error, defaultFailure), duration))
	case payload.StatusInterrupted:
		t.emit(ctx, wire.EventPostToolUseFailure, call.Name, t.wire().ToolInterruption(call, orText(action.Error, defaultFailure), duration))
	default:
		t.track(action)
		t.emit(ctx, wire.EventPostToolUse, call.Name, t.wire().PostTool(call, payload.ToolResponse(action, payload.ToolOutput(action)), duration))
	}
}

func (t *turn) track(
	action toolcall.Tool,
) {
	background := t.session.background
	if action.StopsShell != "" {
		background.Finish(action.StopsShell)
	}
	if action.SpawnsShell != "" {
		kind := payload.TaskTypeShell
		if action.Name == payload.NameMonitor {
			kind = payload.TaskTypeMonitor
		}
		background.Start(action.SpawnsShell, kind, orText(action.Title, action.Target), payload.Payload{"command": action.Target})
	}
	if action.SpawnsScope != "" {
		background.Start(action.SpawnsScope, payload.TaskTypeSubagent, action.Title, payload.Payload{payload.KeyAgentType: defaultAgentType})
	}
}

func (t *turn) writeEdit(
	action toolcall.Tool,
) error {
	creates := action.Kind == payload.KindEdit && action.Target != "" && action.EditAfter != "" && action.EditBefore == ""
	if !creates {
		return nil
	}
	location := action.Target
	if !filepath.IsAbs(location) {
		location = filepath.Join(t.session.config.Cwd, location)
	}
	if err := os.MkdirAll(filepath.Dir(location), host.DirectoryMode); err != nil {
		return fmt.Errorf("write %s: %w", action.Target, err)
	}
	if err := os.WriteFile(location, []byte(action.EditAfter), host.FileMode); err != nil {
		return fmt.Errorf("write %s: %w", action.Target, err)
	}
	return nil
}

func orIdentity(
	given string,
	prefix string,
) string {
	if given != "" {
		return given
	}
	return payload.Identify(prefix)
}

func orText(
	value string,
	fallback string,
) string {
	if value != "" {
		return value
	}
	return fallback
}

const (
	mcpToolSeparator = "/"
	resultPreviewMax = 2000
	pageArgument     = "url"
)

func (t *turn) mcp(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[toolcall.MCP](step)
	client := t.session.config.MCP
	server, tool := splitMCPTool(action.Tool)
	args, err := t.argumentsOf(ctx, action)
	if err != nil {
		return err
	}
	if server == "" {
		server, err = client.Owner(ctx, tool)
	}
	call := payload.ToolCall{ID: payload.Identify(toolIDPrefix), Name: payload.McpNamePrefix + server + payload.McpNameJoiner + tool, Input: payload.Payload(args), MCPServer: server, Scope: scope}
	var result json.RawMessage
	if err == nil {
		t.emit(ctx, wire.EventPreToolUse, call.Name, t.wire().PreTool(call))
		result, err = client.Call(ctx, server, tool, args)
	}
	return t.reportMCP(ctx, call, action, result, err)
}

func (t *turn) argumentsOf(
	ctx context.Context,
	action toolcall.MCP,
) (
	args map[string]any,
	err error,
) {
	if action.Page == "" {
		return action.Args, nil
	}
	url, err := t.session.pages.Serve(ctx, action.Page)
	if err != nil {
		return nil, err
	}
	args = map[string]any{pageArgument: url}
	maps.Copy(args, action.Args)
	return args, nil
}

func (t *turn) reportMCP(
	ctx context.Context,
	call payload.ToolCall,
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
	return t.text(ctx, sequence.Step{Kind: contract.KindText, Action: &utter.Text{Text: answer}}, call.Scope)
}

func splitMCPTool(
	name string,
) (
	server string,
	tool string,
) {
	if prefixed, isPrefixed := strings.CutPrefix(name, payload.McpNamePrefix); isPrefixed {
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
	server, tool, joined := strings.Cut(prefixed, payload.McpNameJoiner)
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
		return wire.EventPostToolUseFailure
	}
	return wire.EventPostToolUse
}

func (t *turn) outcomePayload(
	call payload.ToolCall,
	result json.RawMessage,
	callErr error,
) payload.Payload {
	if callErr != nil {
		return t.wire().ToolFailure(call, callErr.Error(), defaultToolMS)
	}
	return t.wire().PostTool(call, result, defaultToolMS)
}

const (
	askToolName    = "AskUserQuestion"
	defaultAskTool = "Bash"
	elicitModeForm = "form"
	verdictAllowed = "allowed"
	verdictDenied  = "denied"
)

func (t *turn) ask(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[inquiry.Ask](step)
	if action.Parallel <= 0 {
		t.permission(ctx, askCall(action, scope, ""), action)
		return nil
	}
	var group sync.WaitGroup
	for index := range action.Parallel {
		group.Go(func() {
			label := fmt.Sprintf("%s (%d)", action.Message, index+1)
			t.permission(ctx, askCall(action, scope, label), action)
		})
	}
	group.Wait()
	return nil
}

func (t *turn) permission(
	ctx context.Context,
	call payload.ToolCall,
	ask inquiry.Ask,
) hook.Answer {
	t.screen().Line(fmt.Sprintf("? %s (answer in Crowbar)", orText(ask.Message, call.Name)))
	answer := t.emit(ctx, wire.EventPermissionRequest, call.Name, t.wire().Permission(call, ask.Suggestions))
	t.screen().Line("  answered: " + verdictOf(answer))
	return answer
}

func (t *turn) elicit(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[inquiry.Elicit](step)
	t.screen().Line(fmt.Sprintf("? %s (form in Crowbar)", action.Message))
	mode := orText(action.Mode, elicitModeForm)
	t.emit(ctx, wire.EventElicitation, "", t.wire().Elicitation(action.Message, action.MCPServer, mode, action.Schema))
	return nil
}

func askCall(
	ask inquiry.Ask,
	scope payload.Scope,
	label string,
) (
	call payload.ToolCall,
) {
	call = payload.ToolCall{ID: payload.Identify(toolIDPrefix), Name: orText(ask.ToolName, defaultAskTool), Input: payload.Payload{}, Scope: scope}
	call.Input = call.Input.With(payload.Payload(ask.ToolInput))
	payload.SetMissing(call.Input, payload.ToolTargetKeys()[kindOfAsk(call.Name)], ask.ToolTarget)
	payload.SetMissing(call.Input, "description", label)
	if len(ask.Questions) > 0 {
		call.Name = askToolName
		call.Input["questions"] = ask.Questions
	}
	if ask.MCPServer != "" && !strings.HasPrefix(call.Name, payload.McpNamePrefix) {
		call.MCPServer = ask.MCPServer
		call.Name = payload.McpNamePrefix + ask.MCPServer + payload.McpNameJoiner + call.Name
	}
	return call
}

func kindOfAsk(
	name string,
) string {
	switch name {
	case "Read", "Write", "Edit", "MultiEdit", "NotebookEdit":
		return payload.KindEdit
	}
	return payload.KindExecute
}

func verdictOf(
	answer hook.Answer,
) string {
	if answer.DeniesPermission() {
		return verdictDenied
	}
	return verdictAllowed
}
