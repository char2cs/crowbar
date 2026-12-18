package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

const hangScript = "steps:\n  - do: hang\n"

func TestResumeAcceptsTheBlockTheSessionWasCreatedWith(t *testing.T) {
	r := testkit.NewRig(t, hangScript)
	session := r.Client.Create("crw")

	response := r.Client.Call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": testkit.Editor("crw")})

	require.Equal(t, session, testkit.Object(response["result"])["session_id"])
}

func TestResumeRefusesWhatTheGatewayPinnedDifferently(t *testing.T) {
	tests := []struct {
		name    string
		session func(p *testkit.WirePeer) string
		editor  map[string]any
	}{
		{name: "changed block", session: func(p *testkit.WirePeer) string { return p.Create("crw") }, editor: testkit.Editor("crw", "crw_git")},
		{name: "unknown session", session: func(*testkit.WirePeer) string { return "gone" }, editor: testkit.Editor("crw")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.NewRig(t, hangScript)
			session := tc.session(r.Client)

			response := r.Client.Call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": tc.editor})

			testkit.RequireSessionLost(t, response)
		})
	}
}

func TestCallsWithMalformedParamsAreInvalid(t *testing.T) {
	for _, method := range []string{"session.create", "session.resume", "prompt.submit", "session.interrupt"} {
		t.Run(method, func(t *testing.T) {
			r := testkit.NewRig(t, hangScript)

			response := r.Client.Call(method, "not an object")

			require.EqualValues(t, -32602, testkit.ErrorOf(response)["code"])
		})
	}
}

func TestSubmitAndInterruptRefuseASessionTheGatewayLost(t *testing.T) {
	for _, method := range []string{"prompt.submit", "session.interrupt"} {
		t.Run(method, func(t *testing.T) {
			r := testkit.NewRig(t, hangScript)

			response := r.Client.Call(method, map[string]any{"session_id": "gone", "text": "hi", "execution_generation": "gen-1"})

			testkit.RequireSessionLost(t, response)
		})
	}
}

func TestSubmitWhileATurnRunsIsBusy(t *testing.T) {
	r := testkit.NewRig(t, hangScript)
	session := r.Client.Create()
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "first")))
	r.Client.Until("message.start")

	response := r.Client.Submit(session, "second")

	require.EqualValues(t, -32000, testkit.ErrorOf(response)["code"])
	require.Equal(t, "session_busy", testkit.ErrorOf(response)["message"])
}

func TestInterruptIsFencedOnTheRunningGeneration(t *testing.T) {
	r := testkit.NewRig(t, hangScript)
	session := r.Client.Create()
	submitted := r.Client.Submit(session, "go")
	generation := testkit.Object(submitted["result"])["execution_generation"]
	r.Client.Until("message.start")

	stale := r.Client.Call("session.interrupt", map[string]any{"session_id": session, "execution_generation": "gen-0"})
	require.EqualValues(t, -32602, testkit.ErrorOf(stale)["code"])
	require.Equal(t, "stale_generation", testkit.ErrorOf(stale)["message"])

	accepted := r.Client.Call("session.interrupt", map[string]any{"session_id": session, "execution_generation": generation})
	require.Nil(t, testkit.ErrorOf(accepted))
	events := r.Client.Until("message.complete")
	last := events[len(events)-1]
	require.Equal(t, "interrupted", testkit.PayloadOf(last)["status"])
	require.Equal(t, generation, last["execution_generation"])
}
