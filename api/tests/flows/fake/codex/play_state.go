package codex

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func playPlan(
	_ context.Context,
	t *turn,
	plan *script.Plan,
) error {
	steps := make([]any, 0, len(plan.Steps))
	for _, item := range plan.Steps {
		steps = append(steps, map[string]any{"step": item.Text, "status": planStatus(item.Status)})
	}
	return t.send(notifyPlan, map[string]any{"explanation": nilIfEmpty(plan.Message), "plan": steps})
}

func planStatus(
	status string,
) string {
	switch status {
	case scriptInProgress, scriptActive:
		return statusInProgress
	case statusCompleted, scriptDone:
		return statusCompleted
	}
	return scriptPending
}

func playDiff(
	_ context.Context,
	t *turn,
	diff *script.Diff,
) error {
	return t.send(notifyDiff, map[string]any{"diff": diff.Text})
}

func playTelemetry(
	_ context.Context,
	t *turn,
	telemetry *script.Telemetry,
) error {
	hasTokens := telemetry.InputTokens > 0 || telemetry.OutputTokens > 0
	if hasTokens || len(telemetry.Context) > 0 {
		if err := t.send(notifyTokenUsage, map[string]any{"tokenUsage": tokenUsage(telemetry)}); err != nil {
			return err
		}
	}
	if len(telemetry.RateLimits) == 0 {
		return nil
	}
	return t.conn.wire.notify(notifyRateLimits, map[string]any{"rateLimits": rateLimits(telemetry.RateLimits)})
}

func tokenUsage(
	telemetry *script.Telemetry,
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
		"primary":   rateWindow(windows["five_hour"], fiveHourWindowMins),
		"secondary": rateWindow(windows["seven_day"], sevenDayWindowMins),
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

func playCompact(
	ctx context.Context,
	t *turn,
	compact *script.Compact,
) error {
	item := map[string]any{"type": itemCompaction, "id": t.newID()}
	if err := t.itemStarted(item); err != nil {
		return err
	}
	if compact.Hold {
		return playHang(ctx, t)
	}
	if err := t.pause(ctx, compact.MS); err != nil {
		return err
	}
	return t.itemCompleted(item)
}
