package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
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
	scope Scope,
) error {
	action := actionOf[toolcall.Tool](step)
	call := toolCallOf(action, scope)
	t.screen().Line(fmt.Sprintf("* %s %s", action.Name, action.Target))
	if t.emit(ctx, eventPreToolUse, call.Name, t.wire().PreTool(call)).DeniesTool() {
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
	scope Scope,
) ToolCall {
	return ToolCall{
		ID:        orIdentity(action.ID, toolIDPrefix),
		Name:      toolName(action),
		Input:     toolInput(action),
		MCPServer: action.MCPServer,
		Scope:     scope,
	}
}

func (t *turn) retry(
	ctx context.Context,
	step sequence.Step,
	scope Scope,
) error {
	action := actionOf[sequence.Retry](step)
	call := toolCallOf(action.Tool, scope)
	t.screen().Line(fmt.Sprintf("* %s %s", action.Name, action.Target))
	released := make(chan Answer, retryDeliveries)
	for range retryDeliveries {
		go func() {
			t.emit(ctx, eventPreToolUse, call.Name, t.wire().PreTool(call))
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
	call ToolCall,
	action toolcall.Tool,
) {
	t.screen().Print(action.OutputStream)
	duration := orDefault(action.MS, defaultToolMS)
	t.pause(ctx, duration)
	switch action.Status {
	case statusOpen:
	case statusFail:
		t.emit(ctx, eventPostToolUseFailure, call.Name, t.wire().ToolFailure(call, orText(action.Error, defaultFailure), duration))
	case statusInterrupted:
		t.emit(ctx, eventPostToolUseFailure, call.Name, t.wire().ToolInterruption(call, orText(action.Error, defaultFailure), duration))
	default:
		t.track(action)
		t.emit(ctx, eventPostToolUse, call.Name, t.wire().PostTool(call, toolResponse(action, toolOutput(action)), duration))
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
		kind := taskTypeShell
		if action.Name == nameMonitor {
			kind = taskTypeMonitor
		}
		background.Start(action.SpawnsShell, kind, orText(action.Title, action.Target), Payload{"command": action.Target})
	}
	if action.SpawnsScope != "" {
		background.Start(action.SpawnsScope, taskTypeSubagent, action.Title, Payload{keyAgentType: defaultAgentType})
	}
}

func (t *turn) writeEdit(
	action toolcall.Tool,
) error {
	creates := action.Kind == kindEdit && action.Target != "" && action.EditAfter != "" && action.EditBefore == ""
	if !creates {
		return nil
	}
	location := action.Target
	if !filepath.IsAbs(location) {
		location = filepath.Join(t.session.config.Cwd, location)
	}
	if err := os.MkdirAll(filepath.Dir(location), directoryMode); err != nil {
		return fmt.Errorf("write %s: %w", action.Target, err)
	}
	if err := os.WriteFile(location, []byte(action.EditAfter), fileMode); err != nil {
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
	return identify(prefix)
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
