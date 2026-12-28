package session

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/setting"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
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
	_ payload.Scope,
) error {
	action := actionOf[sequence.Subagent](step)
	inner := payload.Scope{AgentID: orIdentity(action.ID, agentIDPrefix), AgentType: orText(action.Type, defaultAgentType)}
	t.emit(ctx, wire.EventSubagentStart, "", t.wire().SubagentStart(inner))
	if err := t.play(ctx, action.Steps, inner); err != nil {
		return err
	}
	if action.Status == payload.StatusOpen {
		return nil
	}
	t.session.background.Finish(inner.AgentID)
	t.emit(ctx, wire.EventSubagentStop, "", t.wire().SubagentStop(inner, action.Result, t.session.background.Running()))
	return nil
}

func (t *turn) planStep(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[progress.PlanStep](step)
	switch action.Status {
	case "", statusPending:
		t.emit(ctx, wire.EventTaskCreated, "", t.wire().Task(wire.EventTaskCreated, scope, action.ID, action.Text, action.Detail))
	case statusDone:
		t.emit(ctx, wire.EventTaskCompleted, "", t.wire().Task(wire.EventTaskCompleted, scope, action.ID, action.Text, action.Detail))
	default:
		t.updateTask(ctx, action, scope)
	}
	return nil
}

func (t *turn) updateTask(
	ctx context.Context,
	action progress.PlanStep,
	scope payload.Scope,
) {
	status := map[string]string{statusActive: "in_progress", statusRemoved: "deleted"}[action.Status]
	call := payload.ToolCall{
		ID:    payload.Identify(toolIDPrefix),
		Name:  toolTaskUpdate,
		Input: payload.Payload{"taskId": action.ID, "subject": action.Text, "status": status},
		Scope: scope,
	}
	response := payload.Payload{"statusChange": payload.Payload{"to": status}}
	t.emit(ctx, wire.EventPostToolUse, call.Name, t.wire().PostTool(call, response, defaultToolMS))
}

const (
	triggerManual    = "manual"
	compactSummary   = "Conversation compacted."
	compactNotice    = "[compacting]"
	defaultCompactMS = 600
)

func (t *turn) compact(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[disrupt.Compact](step)
	trigger := action.Trigger
	if trigger == "" {
		trigger = triggerManual
	}
	t.screen().Line(compactNotice)
	t.emit(ctx, wire.EventPreCompact, "", t.wire().PreCompact(trigger))
	if action.Hold {
		return t.hold(ctx)
	}
	if err := t.compacting(ctx, action); err != nil {
		return err
	}
	if err := t.showLine(ctx); err != nil {
		return err
	}
	t.emit(ctx, wire.EventPostCompact, "", t.wire().PostCompact(trigger, compactSummary))
	return nil
}

func (t *turn) compacting(
	ctx context.Context,
	action disrupt.Compact,
) error {
	if action.Until != "" {
		return t.session.config.Input.Await(ctx, action.Until)
	}
	t.pause(ctx, orDefault(action.MS, defaultCompactMS))
	return nil
}

func (t *turn) compactManually(
	ctx context.Context,
) error {
	return t.compact(ctx, sequence.Step{Kind: contract.KindCompact, Action: &disrupt.Compact{Trigger: triggerManual}}, payload.Scope{})
}

func (t *turn) telemetry(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	frame := payload.Payload{wire.KeySessionID: t.wire().SessionID, wire.KeyTranscriptPath: t.wire().TranscriptPath, wire.KeyCwd: t.wire().Cwd}
	t.emit(ctx, setting.StatusLineEvent, "", frame.With(payload.StatusFields(actionOf[progress.Telemetry](step))))
	return nil
}
