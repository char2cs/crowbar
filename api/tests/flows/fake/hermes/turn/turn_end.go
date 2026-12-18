package turn

import (
	"cmp"
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

func (t *Turn) subagent(
	ctx context.Context,
	action *sequence.Subagent,
) error {
	id := cmp.Or(action.ID, t.mint("subagent"))
	start := map[string]any{"subagent_id": id, "goal": action.Title}
	if err := t.emit(rpc.EventSubagentStart, start); err != nil {
		return err
	}
	if err := t.execute(ctx, action.Steps); err != nil {
		return err
	}
	done := map[string]any{
		"subagent_id": id,
		"goal":        action.Title,
		"status":      cmp.Or(action.Status, rpc.StatusSubagent),
		"summary":     action.Result,
		"tool_count":  action.ToolUses,
	}
	return t.emit(rpc.EventSubagentComplete, done)
}

func (t *Turn) repeat(
	ctx context.Context,
	action *sequence.Repeat,
) error {
	for range action.Times {
		if err := t.execute(ctx, action.Steps); err != nil {
			return err
		}
	}
	return nil
}

func (t *Turn) telemetry(
	_ context.Context,
	action *progress.Telemetry,
) error {
	usage := map[string]any{
		"input":           action.InputTokens,
		"output":          action.OutputTokens,
		"context_used":    action.Context["used_tokens"],
		"context_max":     action.Context["capacity_tokens"],
		"context_percent": action.Context["used_percent"],
		"cost_usd":        action.Cost["total_usd"],
		"model":           action.Model["id"],
	}
	return t.emit(rpc.EventSessionUsage, map[string]any{"usage": usage})
}

func (t *Turn) stop(
	_ context.Context,
	action *sequence.Stop,
) error {
	text := ""
	if action.Message != nil {
		text = *action.Message
	}
	t.complete(cmp.Or(action.Status, rpc.StatusComplete), text)
	return ErrTurnEnded
}

func (t *Turn) fail(
	_ context.Context,
	action *disrupt.Fail,
) error {
	payload := map[string]any{
		"status":         rpc.StatusError,
		"text":           action.Message,
		"error":          action.Reason,
		"failure_reason": action.Detail,
		"error_surface":  map[string]any{"code": action.Kind},
	}
	if err := t.emit(rpc.EventMessageComplete, payload); err != nil {
		return err
	}
	return ErrTurnEnded
}

func (t *Turn) exit(
	_ context.Context,
	action *disrupt.Exit,
) error {
	return t.leave(action.ExitCode())
}

func (t *Turn) slowExit(
	ctx context.Context,
	action *disrupt.Sleep,
) error {
	if err := t.pause(ctx, action.MS); err != nil {
		return err
	}
	return t.leave(0)
}

func (t *Turn) leave(code int) error {
	t.Gateway.DropConns()
	t.Deps.Exit(code)
	return ErrTurnEnded
}

func (t *Turn) loseSession(context.Context) error {
	lostErr := t.Gateway.LoseSessions()
	t.Gateway.DropConns()
	return errors.Join(lostErr, ErrTurnEnded)
}
