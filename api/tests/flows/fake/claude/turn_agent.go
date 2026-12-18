package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

const (
	defaultAgentType = "general-purpose"
	agentIDPrefix    = "a"
	statusPending    = "pending"
	statusActive     = "active"
	statusDone       = "done"
	statusRemoved    = "removed"
	toolTaskUpdate   = "TaskUpdate"
)

func (t *turn) subagent(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	action := actionOf[sequence.Subagent](step)
	inner := Scope{AgentID: orIdentity(action.ID, agentIDPrefix), AgentType: orText(action.Type, defaultAgentType)}
	t.emit(ctx, eventSubagentStart, "", t.wire().SubagentStart(inner))
	if err := t.play(ctx, action.Steps, inner); err != nil {
		return err
	}
	if action.Status == statusOpen {
		return nil
	}
	t.session.background.Finish(inner.AgentID)
	t.emit(ctx, eventSubagentStop, "", t.wire().SubagentStop(inner, action.Result, t.session.background.Running()))
	return nil
}

func (t *turn) planStep(
	ctx context.Context,
	step sequence.Step,
	scope Scope,
) error {
	action := actionOf[progress.PlanStep](step)
	switch action.Status {
	case "", statusPending:
		t.emit(ctx, eventTaskCreated, "", t.wire().Task(eventTaskCreated, scope, action.ID, action.Text, action.Detail))
	case statusDone:
		t.emit(ctx, eventTaskCompleted, "", t.wire().Task(eventTaskCompleted, scope, action.ID, action.Text, action.Detail))
	default:
		t.updateTask(ctx, action, scope)
	}
	return nil
}

func (t *turn) updateTask(
	ctx context.Context,
	action progress.PlanStep,
	scope Scope,
) {
	status := map[string]string{statusActive: "in_progress", statusRemoved: "deleted"}[action.Status]
	call := ToolCall{
		ID:    identify(toolIDPrefix),
		Name:  toolTaskUpdate,
		Input: Payload{"taskId": action.ID, "subject": action.Text, "status": status},
		Scope: scope,
	}
	response := Payload{"statusChange": Payload{"to": status}}
	t.emit(ctx, eventPostToolUse, call.Name, t.wire().PostTool(call, response, defaultToolMS))
}
