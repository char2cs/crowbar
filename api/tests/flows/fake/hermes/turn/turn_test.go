package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestTurnStreamsAReplyAndStampsEveryFrame(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: text\n    text: hello there\n")
	session := r.Client.Create()
	submitted := r.Client.Submit(session, "go")
	result := testkit.Object(submitted["result"])

	events := r.Client.Until("message.complete")

	require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, testkit.Kinds(events))
	for _, event := range events {
		require.Equal(t, session, event["session_id"])
		require.Equal(t, result["admission_id"], event["admission_id"])
		require.Equal(t, result["execution_generation"], event["execution_generation"])
	}
	require.Equal(t, map[string]any{"status": "complete", "text": "hello there"}, testkit.PayloadOf(events[3]))
	require.Equal(t, map[string]any{"iteration": float64(1)}, testkit.PayloadOf(events[1]))
}

func TestTurnsOnOneSessionGetFreshGenerations(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: text\n    text: again\n")
	session := r.Client.Create()

	first := testkit.Object(r.Client.Submit(session, "one")["result"])
	r.Client.Until("message.complete")
	var second map[string]any
	require.Eventually(t, func() bool {
		response := r.Client.Submit(session, "two")
		if testkit.ErrorOf(response) != nil {
			return false
		}
		second = testkit.Object(response["result"])
		return true
	}, testkit.Wait, testkit.Wait/100)

	require.NotEqual(t, first["execution_generation"], second["execution_generation"])
}
