package hermesfake

import (
	"cmp"
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func (t *turn) subagent(
	ctx context.Context,
	action *script.Subagent,
) error {
	id := cmp.Or(action.ID, t.mint("subagent"))
	start := map[string]any{"subagent_id": id, "goal": action.Title}
	if err := t.emit(eventSubagentStart, start); err != nil {
		return err
	}
	if err := t.execute(ctx, action.Steps); err != nil {
		return err
	}
	done := map[string]any{
		"subagent_id": id,
		"goal":        action.Title,
		"status":      cmp.Or(action.Status, statusSubagent),
		"summary":     action.Result,
		"tool_count":  action.ToolUses,
	}
	return t.emit(eventSubagentComplete, done)
}

func (t *turn) repeat(
	ctx context.Context,
	action *script.Repeat,
) error {
	for range action.Times {
		if err := t.execute(ctx, action.Steps); err != nil {
			return err
		}
	}
	return nil
}

func (t *turn) telemetry(
	_ context.Context,
	action *script.Telemetry,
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
	return t.emit(eventSessionUsage, map[string]any{"usage": usage})
}

func (t *turn) stop(
	_ context.Context,
	action *script.Stop,
) error {
	text := ""
	if action.Message != nil {
		text = *action.Message
	}
	t.complete(cmp.Or(action.Status, statusComplete), text)
	return ErrTurnEnded
}

func (t *turn) fail(
	_ context.Context,
	action *script.Fail,
) error {
	payload := map[string]any{
		"status":         statusError,
		"text":           action.Message,
		"error":          action.Reason,
		"failure_reason": action.Detail,
		"error_surface":  map[string]any{"code": action.Kind},
	}
	if err := t.emit(eventMessageComplete, payload); err != nil {
		return err
	}
	return ErrTurnEnded
}

func (t *turn) exit(
	_ context.Context,
	action *script.Exit,
) error {
	return t.leave(action.ExitCode())
}

func (t *turn) slowExit(
	ctx context.Context,
	action *script.Sleep,
) error {
	if err := t.pause(ctx, action.MS); err != nil {
		return err
	}
	return t.leave(0)
}

func (t *turn) leave(code int) error {
	t.gateway.dropConns()
	t.gateway.deps.Exit(code)
	return ErrTurnEnded
}

func (t *turn) loseSession(context.Context) error {
	lostErr := t.gateway.loseSessions()
	t.gateway.dropConns()
	return errors.Join(lostErr, ErrTurnEnded)
}
