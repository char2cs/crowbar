package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnTelemetryReachesTheStatusLine(t *testing.T) {
	steps := `steps:
  - do: telemetry
    context: {capacity_tokens: 200000, used_tokens: 80000, used_percent: 40, remaining_percent: 60}
    output_tokens: 4200
    cost: {total_usd: 1.84, api_duration_ms: 52000}
    model: {id: fake, display_name: Fake}
    rate_limits: {five_hour: {used_percent: 35, resets_at: 1795000000}}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	status := h.named("telemetry")
	require.Len(t, status, 1)
	for field, want := range map[string]int{
		"context_window_size": 200000, "total_input_tokens": 80000, "total_output_tokens": 4200,
		"used_percentage": 40, "remaining_percentage": 60,
	} {
		require.Equal(t, want, number(t, dig(t, status[0], "context_window", field)), field)
	}
	require.Equal(t, 52000, number(t, dig(t, status[0], "cost", "total_api_duration_ms")))
	require.Equal(t, map[string]any{"id": "fake", "display_name": "Fake"}, status[0]["model"])
	require.Equal(t, 35, number(t, dig(t, status[0], "rate_limits", "five_hour", "used_percentage")))
	require.Equal(t, 1795000000, number(t, dig(t, status[0], "rate_limits", "five_hour", "resets_at")))
	require.Equal(t, "11111111-2222-4333-8444-555555555555", status[0]["session_id"])
}
