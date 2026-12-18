package main

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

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
	scope Scope,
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
	call ToolCall,
	ask inquiry.Ask,
) Answer {
	t.screen().Line(fmt.Sprintf("? %s (answer in Crowbar)", orText(ask.Message, call.Name)))
	answer := t.emit(ctx, eventPermissionRequest, call.Name, t.wire().Permission(call, ask.Suggestions))
	t.screen().Line("  answered: " + verdictOf(answer))
	return answer
}

func (t *turn) elicit(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	action := actionOf[inquiry.Elicit](step)
	t.screen().Line(fmt.Sprintf("? %s (form in Crowbar)", action.Message))
	mode := orText(action.Mode, elicitModeForm)
	t.emit(ctx, eventElicitation, "", t.wire().Elicitation(action.Message, action.MCPServer, mode, action.Schema))
	return nil
}

func askCall(
	ask inquiry.Ask,
	scope Scope,
	label string,
) (
	call ToolCall,
) {
	call = ToolCall{ID: identify(toolIDPrefix), Name: orText(ask.ToolName, defaultAskTool), Input: Payload{}, Scope: scope}
	call.Input = call.Input.With(Payload(ask.ToolInput))
	setMissing(call.Input, toolTargetKeys()[kindOfAsk(call.Name)], ask.ToolTarget)
	setMissing(call.Input, "description", label)
	if len(ask.Questions) > 0 {
		call.Name = askToolName
		call.Input["questions"] = ask.Questions
	}
	if ask.MCPServer != "" && !strings.HasPrefix(call.Name, mcpNamePrefix) {
		call.MCPServer = ask.MCPServer
		call.Name = mcpNamePrefix + ask.MCPServer + mcpNameJoiner + call.Name
	}
	return call
}

func kindOfAsk(
	name string,
) string {
	switch name {
	case "Read", "Write", "Edit", "MultiEdit", "NotebookEdit":
		return kindEdit
	}
	return kindExecute
}

func verdictOf(
	answer Answer,
) string {
	if answer.DeniesPermission() {
		return verdictDenied
	}
	return verdictAllowed
}
