package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnStreamsAReplyAndStampsEveryFrame(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hello there\n")
	session := r.client.create()
	submitted := r.client.submit(session, "go")
	result := object(submitted["result"])

	events := r.client.until("message.complete")

	require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, kinds(events))
	for _, event := range events {
		require.Equal(t, session, event["session_id"])
		require.Equal(t, result["admission_id"], event["admission_id"])
		require.Equal(t, result["execution_generation"], event["execution_generation"])
	}
	require.Equal(t, map[string]any{"status": "complete", "text": "hello there"}, payloadOf(events[3]))
	require.Equal(t, map[string]any{"iteration": float64(1)}, payloadOf(events[1]))
}

func TestTurnsOnOneSessionGetFreshGenerations(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: again\n")
	session := r.client.create()

	first := object(r.client.submit(session, "one")["result"])
	r.client.until("message.complete")
	var second map[string]any
	require.Eventually(t, func() bool {
		response := r.client.submit(session, "two")
		if errorOf(response) != nil {
			return false
		}
		second = object(response["result"])
		return true
	}, wait, wait/100)

	require.NotEqual(t, first["execution_generation"], second["execution_generation"])
}

func runScript(
	t *testing.T,
	source string,
	prompt string,
) (
	*rig,
	[]map[string]any,
) {
	t.Helper()
	r := newRig(t, source)
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, prompt)))
	return r, r.client.until("message.complete")
}

func texts(
	events []map[string]any,
	kind string,
) (
	found []string,
) {
	for _, event := range events {
		if event["type"] == kind {
			found = append(found, text(payloadOf(event)["text"]))
		}
	}
	return found
}
