package main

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
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "SubagentStart", "PreToolUse", "PostToolUse", "SubagentStop", "Stop"}, h.events())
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
