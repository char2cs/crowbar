package play_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func childMessages(
	messages []testkit.Message,
	thread string,
) (
	own []testkit.Message,
) {
	for _, received := range messages {
		if received.Params["threadId"] == thread {
			own = append(own, received)
		}
	}
	return own
}

func TestPlaySubagent(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantPath   string
		wantStatus any
		wantText   any
	}{
		{
			name:       "runs its steps on its own thread and ends with its result",
			source:     "steps: [{do: subagent, id: kid, title: pong, result: Done, steps: [{do: text, text: inner}]}]\n",
			wantPath:   "/root/pong",
			wantStatus: "completed",
			wantText:   "Done",
		},
		{
			name:       "its last text is the result when none is named",
			source:     "steps: [{do: subagent, id: kid, steps: [{do: text, text: inner}]}]\n",
			wantPath:   "/root",
			wantStatus: "completed",
			wantText:   "inner",
		},
		{
			name:       "failed",
			source:     "steps: [{do: subagent, id: kid, title: x, status: failed, result: broke}]\n",
			wantPath:   "/root/x",
			wantStatus: "failed",
		},
		{
			name:       "interrupted",
			source:     "steps: [{do: subagent, id: kid, title: x, status: interrupted}]\n",
			wantPath:   "/root/x",
			wantStatus: "interrupted",
		},
		{
			name:       "stopped from inside",
			source:     "steps: [{do: subagent, id: kid, title: x, steps: [{do: stop, status: interrupted}]}]\n",
			wantPath:   "/root/x",
			wantStatus: "interrupted",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			started := testkit.Items(messages, "item/started", "subAgentActivity")
			require.Len(t, started, 1)
			require.Equal(t, tc.wantPath, started[0]["agentPath"])
			require.Equal(t, "kid", started[0]["agentThreadId"])
			shape.RequireShape(t, "subagent", started[0], shape.FixtureParams(t, "item_started.subAgentActivity.json")["item"])
			child := childMessages(messages, "kid")
			require.Equal(t, "turn/started", child[0].Method)
			ended := shape.At(testkit.Find(child, "turn/completed").Params, "turn")
			require.Equal(t, tc.wantStatus, shape.At(ended, "status"))
			require.Equal(t, tc.wantText, shape.At(ended, "items", 0, "text"))
			require.Equal(t, "completed", testkit.Completion(messages)["status"])
		})
	}
}

func TestPlaySubagentLeftOpenNeverEnds(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: subagent, id: kid, title: x, status: open}]\n")
	r.Begin()
	messages := r.Turn("go")
	require.NotContains(t, testkit.Trace(childMessages(messages, "kid")), "turn/completed")
	require.Contains(t, testkit.Trace(childMessages(messages, "kid")), "turn/started")
}
