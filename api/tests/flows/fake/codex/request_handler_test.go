package codex_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"
)

func TestRequestThreadStart(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	reply := r.Call("thread/start", map[string]any{"cwd": "/work"})
	started := r.Next()
	require.Equal(t, "thread/started", started.Method)
	require.Equal(t, shape.At(reply.Result, "thread", "id"), shape.At(started.Params, "thread", "id"))
	require.Equal(t, "/work", shape.At(started.Params, "thread", "cwd"))
	shape.RequireShape(t, "thread", started.Params, shape.FixtureParams(t, "thread_started.json"))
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
			plan := testkit.MustPlan(t, "steps: [{do: hang}]\n")
			r := testkit.StartPlan(t, plan, sessions)
			reply := r.Call("thread/resume", map[string]any{"threadId": "old"})
			require.Equal(t, tc.wantCode, reply.Error["code"])
			require.Equal(t, tc.wantThread, shape.At(reply.Result, "thread", "id"))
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
			r := testkit.Start(t, tc.source)
			r.Begin()
			r.Turn("go")
			reply := r.Call("thread/resume", map[string]any{"threadId": r.Thread})
			require.Equal(t, tc.wantResume, reply.Error == nil)
		})
	}
}

func TestRequestTurnStartAnswersBeforeItPlays(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: ok}]\n")
	r.Begin()
	input := []any{map[string]any{"type": "text", "text": "go"}}
	reply := r.Call("turn/start", map[string]any{"threadId": r.Thread, "input": input})
	require.Equal(t, "inProgress", shape.At(reply.Result, "turn", "status"))
	require.Equal(t, "turn/started", r.Next().Method)
}

func TestRequestInterruptOfAnUnknownTurnIsAnswered(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	r.Begin()
	reply := r.Call("turn/interrupt", map[string]any{"threadId": r.Thread, "turnId": "nobody"})
	require.Nil(t, reply.Error)
}

func TestRequestCompaction(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	r.Begin()
	require.Nil(t, r.Call("thread/compact/start", map[string]any{"threadId": r.Thread}).Error)
	messages := r.Collect()
	require.Equal(t, []string{"turn/started", "item/started:contextCompaction", "item/completed:contextCompaction", "thread/status/changed", "turn/completed"}, testkit.Trace(messages))
	shape.RequireShape(t, "turn started", messages[0].Params, shape.FixtureParams(t, "turn_started.json"))
}

func TestRequestInitialize(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	require.Equal(t, "crowbar-fake-codex", r.Call("initialize", map[string]any{"clientInfo": map[string]any{"name": "crowbar"}}).Result["userAgent"])
}
