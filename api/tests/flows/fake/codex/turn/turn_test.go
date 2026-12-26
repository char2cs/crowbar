package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestTurnScopesEveryNotification(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: hi}, {do: tool, name: Bash}]\n")
	r.Begin()
	messages := r.Turn("go")
	turnID := testkit.Completion(messages)["id"]
	threadOnly := map[string]bool{"turn/started": true, "thread/status/changed": true, "turn/completed": true}
	for _, received := range messages {
		require.Equal(t, r.Thread, received.Params["threadId"], received.Method)
		if threadOnly[received.Method] {
			require.NotContains(t, received.Params, "turnId", received.Method)
			continue
		}
		require.Equal(t, turnID, received.Params["turnId"], received.Method)
	}
}

func TestTurnReplyIsTheLastTopLevelText(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: first}, {do: text, text: second}]\n")
	r.Begin()
	closing := shape.At(testkit.Completion(r.Turn("go")), "items", 0)
	require.Equal(t, "second", shape.At(closing, "text"))
	require.Equal(t, "final_answer", shape.At(closing, "phase"))
}

func TestTurnWithoutTextClosesWithoutItems(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: tool, name: Bash}]\n")
	r.Begin()
	require.Empty(t, testkit.Completion(r.Turn("go"))["items"])
}
