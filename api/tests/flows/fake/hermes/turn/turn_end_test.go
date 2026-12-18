package turn_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestSubagentFramesWrapItsNestedSteps(t *testing.T) {
	source := "steps:\n  - do: subagent\n    id: s1\n    title: research\n    result: found it\n    tool_uses: 3\n    steps:\n      - do: tool\n        name: web_search\n"

	_, events := testkit.RunScript(t, source, "go")

	require.Equal(t, []string{
		"message.start", "subagent.start", "agent.step", "tool.start", "tool.complete", "subagent.complete", "message.complete",
	}, testkit.Kinds(events))
	require.Equal(t, map[string]any{"subagent_id": "s1", "goal": "research"}, testkit.PayloadOf(events[1]))
	require.Equal(t, map[string]any{
		"subagent_id": "s1", "goal": "research", "status": "completed", "summary": "found it", "tool_count": float64(3),
	}, testkit.PayloadOf(events[5]))
}

func TestRepeatRunsItsStepsEveryTime(t *testing.T) {
	r, events := testkit.RunScript(t, "steps:\n  - do: repeat\n    times: 2\n    steps:\n      - do: sleep\n        ms: 1\n", "go")

	require.Equal(t, []string{"message.start", "message.complete"}, testkit.Kinds(events))
	require.Equal(t, []time.Duration{time.Millisecond, time.Millisecond}, r.Slept())
}

func TestTelemetryBecomesSessionUsage(t *testing.T) {
	source := "steps:\n  - do: telemetry\n    input_tokens: 10\n    output_tokens: 20\n    context: {used_tokens: 30, capacity_tokens: 100, used_percent: 30}\n    cost: {total_usd: 0.5}\n    model: {id: fake-model}\n"

	_, events := testkit.RunScript(t, source, "go")

	require.Equal(t, map[string]any{"usage": map[string]any{
		"input": float64(10), "output": float64(20),
		"context_used": float64(30), "context_max": float64(100), "context_percent": float64(30),
		"cost_usd": 0.5, "model": "fake-model",
	}}, testkit.PayloadOf(events[1]))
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
			_, events := testkit.RunScript(t, tc.source, "go")

			require.Equal(t, []string{"message.start", "message.complete"}, testkit.Kinds(events))
			require.Equal(t, tc.wantStatus, testkit.PayloadOf(events[1])["status"])
			testkit.RequireFields(t, testkit.PayloadOf(events[1]), tc.wantFields)
		})
	}
}

func awaitExit(
	t *testing.T,
	r *testkit.Rig,
) int {
	t.Helper()
	select {
	case code := <-r.Exits:
		return code
	case <-time.After(testkit.Wait):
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
			r := testkit.NewRig(t, tc.source)
			session := r.Client.Create()
			require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))

			events := r.Client.Until("message.complete")

			require.Equal(t, []string{"message.start"}, testkit.Kinds(events))
			require.Equal(t, tc.wantCode, awaitExit(t, r))
			require.Equal(t, tc.wantDelays, r.Slept())
		})
	}
}

func TestLoseSessionDropsTheConnectionAndEverySession(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: lose-session\n")
	session := r.Client.Create("crw")
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))
	r.Client.Until("message.complete")

	reconnected := r.Dial()
	response := reconnected.Call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": testkit.Editor("crw")})

	testkit.RequireSessionLost(t, response)
}
