package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const hangScript = "steps:\n  - do: hang\n"

func TestResumeAcceptsTheBlockTheSessionWasCreatedWith(t *testing.T) {
	r := newRig(t, hangScript)
	session := r.client.create("crw")

	response := r.client.call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": editor("crw")})

	require.Equal(t, session, object(response["result"])["session_id"])
}

func TestResumeRefusesWhatTheGatewayPinnedDifferently(t *testing.T) {
	tests := []struct {
		name    string
		session func(p *wirePeer) string
		editor  map[string]any
	}{
		{name: "changed block", session: func(p *wirePeer) string { return p.create("crw") }, editor: editor("crw", "crw_git")},
		{name: "unknown session", session: func(*wirePeer) string { return "gone" }, editor: editor("crw")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, hangScript)
			session := tc.session(r.client)

			response := r.client.call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": tc.editor})

			requireSessionLost(t, response)
		})
	}
}

func requireSessionLost(
	t *testing.T,
	response map[string]any,
) {
	t.Helper()
	require.EqualValues(t, 4001, errorOf(response)["code"])
	require.Equal(t, "acp_mcp_policy_conflict", errorOf(response)["message"])
}

func TestCallsWithMalformedParamsAreInvalid(t *testing.T) {
	for _, method := range []string{"session.create", "session.resume", "prompt.submit", "session.interrupt"} {
		t.Run(method, func(t *testing.T) {
			r := newRig(t, hangScript)

			response := r.client.call(method, "not an object")

			require.EqualValues(t, -32602, errorOf(response)["code"])
		})
	}
}

func TestSubmitAndInterruptRefuseASessionTheGatewayLost(t *testing.T) {
	for _, method := range []string{"prompt.submit", "session.interrupt"} {
		t.Run(method, func(t *testing.T) {
			r := newRig(t, hangScript)

			response := r.client.call(method, map[string]any{"session_id": "gone", "text": "hi", "execution_generation": "gen-1"})

			requireSessionLost(t, response)
		})
	}
}

func TestSubmitWhileATurnRunsIsBusy(t *testing.T) {
	r := newRig(t, hangScript)
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "first")))
	r.client.until("message.start")

	response := r.client.submit(session, "second")

	require.EqualValues(t, -32000, errorOf(response)["code"])
	require.Equal(t, "session_busy", errorOf(response)["message"])
}

func TestInterruptIsFencedOnTheRunningGeneration(t *testing.T) {
	r := newRig(t, hangScript)
	session := r.client.create()
	submitted := r.client.submit(session, "go")
	generation := object(submitted["result"])["execution_generation"]
	r.client.until("message.start")

	stale := r.client.call("session.interrupt", map[string]any{"session_id": session, "execution_generation": "gen-0"})
	require.EqualValues(t, -32602, errorOf(stale)["code"])
	require.Equal(t, "stale_generation", errorOf(stale)["message"])

	accepted := r.client.call("session.interrupt", map[string]any{"session_id": session, "execution_generation": generation})
	require.Nil(t, errorOf(accepted))
	events := r.client.until("message.complete")
	last := events[len(events)-1]
	require.Equal(t, "interrupted", payloadOf(last)["status"])
	require.Equal(t, generation, last["execution_generation"])
}
