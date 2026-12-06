package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnScopesEveryNotification(t *testing.T) {
	r := start(t, "steps: [{do: text, text: hi}, {do: tool, name: Bash}]\n")
	r.begin()
	messages := r.turn("go")
	turnID := completion(messages)["id"]
	threadOnly := map[string]bool{"turn/started": true, "thread/status/changed": true, "turn/completed": true}
	for _, received := range messages {
		require.Equal(t, r.thread, received.Params["threadId"], received.Method)
		if threadOnly[received.Method] {
			require.NotContains(t, received.Params, "turnId", received.Method)
			continue
		}
		require.Equal(t, turnID, received.Params["turnId"], received.Method)
	}
}

func TestTurnReplyIsTheLastTopLevelText(t *testing.T) {
	r := start(t, "steps: [{do: text, text: first}, {do: text, text: second}]\n")
	r.begin()
	closing := at(completion(r.turn("go")), "items", 0)
	require.Equal(t, "second", at(closing, "text"))
	require.Equal(t, "final_answer", at(closing, "phase"))
}

func TestTurnWithoutTextClosesWithoutItems(t *testing.T) {
	r := start(t, "steps: [{do: tool, name: Bash}]\n")
	r.begin()
	require.Empty(t, completion(r.turn("go"))["items"])
}
