package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func answerAsks(
	t *testing.T,
	r *testkit.Rig,
	method string,
	count int,
	want map[string]any,
) {
	t.Helper()
	asked := make([]map[string]any, 0, count)
	for range count {
		asked = append(asked, r.Client.NextRequest())
	}
	for _, request := range asked {
		require.Equal(t, method, request["method"])
		params := testkit.Object(request["params"])
		require.NotEmpty(t, params["request_id"])
		testkit.RequireFields(t, params, want)
		r.Client.Answer(request, map[string]any{"choice": "once"})
	}
}

func TestAsksBecomeServerRequestsTheTurnWaitsOn(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantMethod string
		wantParams map[string]any
		wantCount  int
	}{
		{
			name:       "approval",
			source:     "steps:\n  - do: ask\n    message: run it?\n    tool_name: terminal\n    tool_target: ls\n    suggestions:\n      - {choice: session}\n",
			wantMethod: "approval",
			wantParams: map[string]any{
				"description": "run it?",
				"tool_name":   "terminal",
				"command":     "ls",
				"choices":     []any{map[string]any{"choice": "session"}},
			},
			wantCount: 1,
		},
		{
			name:       "clarify",
			source:     "steps:\n  - do: ask\n    questions:\n      - {id: q1, question: 'which?', choices: [a, b]}\n",
			wantMethod: "clarify",
			wantParams: map[string]any{"questions": []any{map[string]any{"id": "q1", "question": "which?", "choices": []any{"a", "b"}}}},
			wantCount:  1,
		},
		{
			name:       "parallel approvals",
			source:     "steps:\n  - do: ask\n    message: both\n    parallel: 2\n",
			wantMethod: "approval",
			wantParams: map[string]any{"description": "both"},
			wantCount:  2,
		},
		{
			name:       "secret by default",
			source:     "steps:\n  - do: elicit\n    message: token?\n",
			wantMethod: "secret",
			wantParams: map[string]any{"prompt": "token?"},
			wantCount:  1,
		},
		{
			name:       "elicitation named by its mode",
			source:     "steps:\n  - do: elicit\n    message: password?\n    mode: sudo\n",
			wantMethod: "sudo",
			wantParams: map[string]any{"prompt": "password?"},
			wantCount:  1,
		},
		{
			name:       "approval before a tool",
			source:     "steps:\n  - do: tool\n    name: terminal\n    target: rm x\n    ask:\n      message: delete?\n",
			wantMethod: "approval",
			wantParams: map[string]any{"description": "delete?", "tool_name": "terminal", "command": "rm x"},
			wantCount:  1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.NewRig(t, tc.source)
			session := r.Client.Create()
			require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))

			answerAsks(t, r, tc.wantMethod, tc.wantCount, tc.wantParams)

			events := r.Client.Until("message.complete")
			require.Equal(t, "complete", testkit.PayloadOf(events[len(events)-1])["status"])
		})
	}
}

func TestAnAskHoldsTheTurnUntilItIsAnswered(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: ask\n    message: ok?\n  - do: text\n    text: after\n")
	session := r.Client.Create()
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))
	request := r.Client.NextRequest()
	before := r.Client.Until("message.start")
	require.Equal(t, []string{"message.start"}, testkit.Kinds(before))

	r.Client.Answer(request, map[string]any{"choice": "deny"})

	require.Equal(t, []string{"agent.step", "message.delta", "message.complete"}, testkit.Kinds(r.Client.Until("message.complete")))
}
