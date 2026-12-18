package play

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func PlayPlan(
	_ context.Context,
	t *turn.Turn,
	plan *progress.Plan,
) error {
	steps := make([]any, 0, len(plan.Steps))
	for _, item := range plan.Steps {
		steps = append(steps, map[string]any{"step": item.Text, "status": planStatus(item.Status)})
	}
	return t.Send(wire.NotifyPlan, map[string]any{"explanation": turn.NilIfEmpty(plan.Message), "plan": steps})
}

func planStatus(
	status string,
) string {
	switch status {
	case wire.ScriptInProgress, wire.ScriptActive:
		return wire.StatusInProgress
	case wire.StatusCompleted, wire.ScriptDone:
		return wire.StatusCompleted
	}
	return wire.ScriptPending
}

func PlayDiff(
	_ context.Context,
	t *turn.Turn,
	diff *utter.Diff,
) error {
	return t.Send(wire.NotifyDiff, map[string]any{"diff": diff.Text})
}

func PlayTelemetry(
	_ context.Context,
	t *turn.Turn,
	telemetry *progress.Telemetry,
) error {
	hasTokens := telemetry.InputTokens > 0 || telemetry.OutputTokens > 0
	if hasTokens || len(telemetry.Context) > 0 {
		if err := t.Send(wire.NotifyTokenUsage, map[string]any{"tokenUsage": tokenUsage(telemetry)}); err != nil {
			return err
		}
	}
	if len(telemetry.RateLimits) == 0 {
		return nil
	}
	return t.Env.Wire.Notify(wire.NotifyRateLimits, map[string]any{"rateLimits": rateLimits(telemetry.RateLimits)})
}

func tokenUsage(
	telemetry *progress.Telemetry,
) map[string]any {
	return map[string]any{
		"total": map[string]any{
			"totalTokens":  telemetry.InputTokens + telemetry.OutputTokens,
			"inputTokens":  telemetry.InputTokens,
			"outputTokens": telemetry.OutputTokens,
		},
		"last":               map[string]any{"totalTokens": telemetry.Context["used_tokens"]},
		"modelContextWindow": telemetry.Context["capacity_tokens"],
	}
}

func rateLimits(
	windows map[string]any,
) map[string]any {
	return map[string]any{
		"primary":   rateWindow(windows["five_hour"], wire.FiveHourWindowMins),
		"secondary": rateWindow(windows["seven_day"], wire.SevenDayWindowMins),
	}
}

func rateWindow(
	raw any,
	minutes int,
) any {
	window, isMap := raw.(map[string]any)
	if !isMap {
		return nil
	}
	return map[string]any{
		"usedPercent":        window["used_percent"],
		"windowDurationMins": minutes,
		"resetsAt":           window["resets_at"],
	}
}

func PlayCompact(
	ctx context.Context,
	t *turn.Turn,
	compact *disrupt.Compact,
) error {
	item := map[string]any{"type": wire.ItemCompaction, "id": t.NewID()}
	if err := t.ItemStarted(item); err != nil {
		return err
	}
	if compact.Hold {
		return PlayHang(ctx, t)
	}
	if err := t.Pause(ctx, compact.MS); err != nil {
		return err
	}
	return t.ItemCompleted(item)
}
