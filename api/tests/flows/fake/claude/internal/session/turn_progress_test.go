package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func assertPlanStep(
	t *testing.T,
	body map[string]any,
	status string,
) {
	t.Helper()
	if status == "" {
		require.Equal(t, "7", body["task_id"])
		require.Equal(t, "Write tests", body["task_subject"])
		require.Equal(t, "more", body["task_description"])
		return
	}
	require.Equal(t, "TaskUpdate", body["tool_name"])
	require.Equal(t, map[string]any{"taskId": "7", "subject": "Write tests", "status": status}, body["tool_input"])
	require.Equal(t, map[string]any{"statusChange": map[string]any{"to": status}}, body["tool_response"])
}

func TestTurnSubagent(t *testing.T) {
	steps := `steps:
  - do: subagent
    id: sub1
    type: explorer
    result: all read
    steps:
      - {do: tool, name: Read, kind: read, target: a.ts}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "SubagentStart", "PreToolUse", "PostToolUse", "SubagentStop", "Stop"}, h.Events())
	for _, event := range []string{"SubagentStart", "PreToolUse", "PostToolUse", "SubagentStop"} {
		body := h.named(event)[0]
		require.Equal(t, "sub1", body["agent_id"], event)
		require.Equal(t, "explorer", body["agent_type"], event)
	}
	require.Equal(t, "all read", h.named("SubagentStop")[0]["last_assistant_message"])
}

func TestTurnSubagentKeepsItsBackgroundTaskUntilItStops(t *testing.T) {
	steps := `steps:
  - {do: tool, name: Task, kind: subagent, spawns_scope: sub1}
  - {do: subagent, id: sub1, status: open}
  - {do: subagent, id: sub2}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	stops := h.named("SubagentStop")
	require.Len(t, stops, 1)
	require.Equal(t, "sub2", stops[0]["agent_id"])
	require.Len(t, stops[0]["background_tasks"], 1)
	require.Len(t, h.named("Stop")[0]["background_tasks"], 1)
}

func TestTurnSubagentDefaultsItsType(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: subagent}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	start := h.named("SubagentStart")[0]
	require.Equal(t, "general-purpose", start["agent_type"])
	require.Regexp(t, `^a[0-9a-f-]{16}$`, start["agent_id"])
}

func TestTurnPlanStep(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		wantEvent  string
		wantStatus string
	}{
		{name: "default is created", status: "", wantEvent: "TaskCreated"},
		{name: "pending is created", status: "pending", wantEvent: "TaskCreated"},
		{name: "done is completed", status: "done", wantEvent: "TaskCompleted"},
		{name: "active is a task update", status: "active", wantEvent: "PostToolUse", wantStatus: "in_progress"},
		{name: "removed is a task update", status: "removed", wantEvent: "PostToolUse", wantStatus: "deleted"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			steps := "steps:\n  - {do: plan-step, id: '7', text: Write tests, detail: more, status: '" + tc.status + "'}\n"
			h := newHarness(t, steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			assertPlanStep(t, h.named(tc.wantEvent)[0], tc.wantStatus)
		})
	}
}

func TestTurnCompact(t *testing.T) {
	tests := []struct {
		name        string
		steps       string
		wantSleeps  []int
		wantTrigger string
	}{
		{
			name:        "defaults to a manual trigger and the default pause",
			steps:       "steps:\n  - {do: compact}\n",
			wantSleeps:  []int{600},
			wantTrigger: "manual",
		},
		{
			name:        "auto trigger with its own pause",
			steps:       "steps:\n  - {do: compact, trigger: auto, ms: 800}\n",
			wantSleeps:  []int{800},
			wantTrigger: "auto",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "PreCompact", "PostCompact", "Stop"}, h.Events())
			require.Equal(t, tc.wantSleeps, h.sleeper.Slept)
			require.Equal(t, tc.wantTrigger, h.named("PostCompact")[0]["trigger"])
			require.Contains(t, h.out.String(), "[compacting]")
		})
	}
}

func TestTurnCompactHoldNeverFinishes(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: compact, hold: true}\n", nil, "")
	require.ErrorIs(t, h.promptUntilHeld("go"), context.Canceled)
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "PreCompact"}, h.Events())
}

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
