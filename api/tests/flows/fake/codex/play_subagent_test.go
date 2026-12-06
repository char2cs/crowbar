package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func childMessages(
	messages []message,
	thread string,
) (
	own []message,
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
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			started := items(messages, "item/started", "subAgentActivity")
			require.Len(t, started, 1)
			require.Equal(t, tc.wantPath, started[0]["agentPath"])
			require.Equal(t, "kid", started[0]["agentThreadId"])
			requireShape(t, "subagent", started[0], fixtureParams(t, "item_started.subAgentActivity.json")["item"])
			child := childMessages(messages, "kid")
			require.Equal(t, "turn/started", child[0].Method)
			ended := at(find(child, "turn/completed").Params, "turn")
			require.Equal(t, tc.wantStatus, at(ended, "status"))
			require.Equal(t, tc.wantText, at(ended, "items", 0, "text"))
			require.Equal(t, "completed", completion(messages)["status"])
		})
	}
}

func TestPlaySubagentLeftOpenNeverEnds(t *testing.T) {
	r := start(t, "steps: [{do: subagent, id: kid, title: x, status: open}]\n")
	r.begin()
	messages := r.turn("go")
	require.NotContains(t, trace(childMessages(messages, "kid")), "turn/completed")
	require.Contains(t, trace(childMessages(messages, "kid")), "turn/started")
}
