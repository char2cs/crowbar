package codex_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"
)

func TestRequestThreadStart(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	reply := r.call("thread/start", map[string]any{"cwd": "/work"})
	started := r.next()
	require.Equal(t, "thread/started", started.Method)
	require.Equal(t, at(reply.Result, "thread", "id"), at(started.Params, "thread", "id"))
	require.Equal(t, "/work", at(started.Params, "thread", "cwd"))
	requireShape(t, "thread", started.Params, fixtureParams(t, "thread_started.json"))
}

func TestRequestThreadResume(t *testing.T) {
	tests := []struct {
		name       string
		prepare    func(t *testing.T, sessions port.Sessions)
		wantCode   any
		wantThread any
	}{
		{name: "a thread nobody wrote", prepare: func(
			*testing.T,
			port.Sessions,
		) {
		}, wantCode: float64(-32600)},
		{name: "a thread that was recorded", prepare: func(
			t *testing.T,
			s port.Sessions,
		) {
			t.Helper()
			require.NoError(t, s.Remember("old"))
		}, wantThread: "old"},
		{name: "a thread whose session was lost", prepare: func(
			t *testing.T,
			s port.Sessions,
		) {
			t.Helper()
			require.NoError(t, s.Remember("old"))
			require.NoError(t, s.Refuse("old"))
		}, wantCode: float64(-32600)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sessions := port.NewFileSessions(t.TempDir())
			tc.prepare(t, sessions)
			plan := mustPlan(t, "steps: [{do: hang}]\n")
			r := startPlan(t, plan, sessions)
			reply := r.call("thread/resume", map[string]any{"threadId": "old"})
			require.Equal(t, tc.wantCode, reply.Error["code"])
			require.Equal(t, tc.wantThread, at(reply.Result, "thread", "id"))
		})
	}
}

func TestRequestResumeFollowsACompletedTurn(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantResume bool
	}{
		{name: "completed", source: "steps: [{do: text, text: ok}]\n", wantResume: true},
		{name: "interrupted", source: "steps: [{do: stop, status: interrupted}]\n"},
		{name: "failed", source: "steps: [{do: fail}]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			r.turn("go")
			reply := r.call("thread/resume", map[string]any{"threadId": r.thread})
			require.Equal(t, tc.wantResume, reply.Error == nil)
		})
	}
}

func TestRequestTurnStartAnswersBeforeItPlays(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	input := []any{map[string]any{"type": "text", "text": "go"}}
	reply := r.call("turn/start", map[string]any{"threadId": r.thread, "input": input})
	require.Equal(t, "inProgress", at(reply.Result, "turn", "status"))
	require.Equal(t, "turn/started", r.next().Method)
}

func TestRequestInterruptOfAnUnknownTurnIsAnswered(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	r.begin()
	reply := r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": "nobody"})
	require.Nil(t, reply.Error)
}

func TestRequestCompaction(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	r.begin()
	require.Nil(t, r.call("thread/compact/start", map[string]any{"threadId": r.thread}).Error)
	messages := r.collect()
	require.Equal(t, []string{"turn/started", "item/started:contextCompaction", "item/completed:contextCompaction", "thread/status/changed", "turn/completed"}, trace(messages))
	requireShape(t, "turn started", messages[0].Params, fixtureParams(t, "turn_started.json"))
}

func TestRequestInitialize(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	require.Equal(t, "crowbar-fake-codex", r.call("initialize", map[string]any{"clientInfo": map[string]any{"name": "crowbar"}}).Result["userAgent"])
}
