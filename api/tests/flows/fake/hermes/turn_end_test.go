package hermesfake_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSubagentFramesWrapItsNestedSteps(t *testing.T) {
	source := "steps:\n  - do: subagent\n    id: s1\n    title: research\n    result: found it\n    tool_uses: 3\n    steps:\n      - do: tool\n        name: web_search\n"

	_, events := runScript(t, source, "go")

	require.Equal(t, []string{
		"message.start", "subagent.start", "agent.step", "tool.start", "tool.complete", "subagent.complete", "message.complete",
	}, kinds(events))
	require.Equal(t, map[string]any{"subagent_id": "s1", "goal": "research"}, payloadOf(events[1]))
	require.Equal(t, map[string]any{
		"subagent_id": "s1", "goal": "research", "status": "completed", "summary": "found it", "tool_count": float64(3),
	}, payloadOf(events[5]))
}

func TestRepeatRunsItsStepsEveryTime(t *testing.T) {
	r, events := runScript(t, "steps:\n  - do: repeat\n    times: 2\n    steps:\n      - do: sleep\n        ms: 1\n", "go")

	require.Equal(t, []string{"message.start", "message.complete"}, kinds(events))
	require.Equal(t, []time.Duration{time.Millisecond, time.Millisecond}, r.slept())
}

func TestTelemetryBecomesSessionUsage(t *testing.T) {
	source := "steps:\n  - do: telemetry\n    input_tokens: 10\n    output_tokens: 20\n    context: {used_tokens: 30, capacity_tokens: 100, used_percent: 30}\n    cost: {total_usd: 0.5}\n    model: {id: fake-model}\n"

	_, events := runScript(t, source, "go")

	require.Equal(t, map[string]any{"usage": map[string]any{
		"input": float64(10), "output": float64(20),
		"context_used": float64(30), "context_max": float64(100), "context_percent": float64(30),
		"cost_usd": 0.5, "model": "fake-model",
	}}, payloadOf(events[1]))
}

func TestStepsThatEndTheTurnEarly(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantStatus string
		wantFields map[string]any
	}{
		{
			name:       "stop completes with its own status and text",
			source:     "steps:\n  - do: stop\n    status: interrupted\n    message: bye\n  - do: text\n    text: never\n",
			wantStatus: "interrupted",
			wantFields: map[string]any{"text": "bye"},
		},
		{
			name:       "stop defaults to a complete turn",
			source:     "steps:\n  - do: stop\n",
			wantStatus: "complete",
			wantFields: map[string]any{"text": ""},
		},
		{
			name:       "fail reports the error surface",
			source:     "steps:\n  - do: fail\n    reason: boom\n    detail: why\n    kind: rate_limit\n    message: text\n  - do: text\n    text: never\n",
			wantStatus: "error",
			wantFields: map[string]any{"error": "boom", "failure_reason": "why", "text": "text", "error_surface": map[string]any{"code": "rate_limit"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, events := runScript(t, tc.source, "go")

			require.Equal(t, []string{"message.start", "message.complete"}, kinds(events))
			require.Equal(t, tc.wantStatus, payloadOf(events[1])["status"])
			requireFields(t, payloadOf(events[1]), tc.wantFields)
		})
	}
}

func awaitExit(
	t *testing.T,
	r *rig,
) int {
	t.Helper()
	select {
	case code := <-r.exits:
		return code
	case <-time.After(wait):
		t.Fatal("the gateway never asked to exit")
		return 0
	}
}

func TestExitStepsCloseTheConnectionAndLeaveWithTheirCode(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantCode   int
		wantDelays []time.Duration
	}{
		{name: "exit code", source: "steps:\n  - do: exit\n    code: 3\n", wantCode: 3},
		{name: "default exit code", source: "steps:\n  - do: exit\n", wantCode: 1},
		{name: "slow exit", source: "steps:\n  - do: slow-exit\n    ms: 40\n", wantDelays: []time.Duration{40 * time.Millisecond}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.source)
			session := r.client.create()
			require.Nil(t, errorOf(r.client.submit(session, "go")))

			events := r.client.until("message.complete")

			require.Equal(t, []string{"message.start"}, kinds(events))
			require.Equal(t, tc.wantCode, awaitExit(t, r))
			require.Equal(t, tc.wantDelays, r.slept())
		})
	}
}

func TestLoseSessionDropsTheConnectionAndEverySession(t *testing.T) {
	r := newRig(t, "steps:\n  - do: lose-session\n")
	session := r.client.create("crw")
	require.Nil(t, errorOf(r.client.submit(session, "go")))
	r.client.until("message.complete")

	reconnected := r.dial()
	response := reconnected.call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": editor("crw")})

	requireSessionLost(t, response)
}
