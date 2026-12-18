package play_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestPlayControlEndsTheTurn(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		wantStatus  string
		wantInfo    any
		wantDetails any
		wantText    any
	}{
		{name: "stop completes with the last text", source: "steps: [{do: text, text: kept}, {do: stop}]\n", wantStatus: "completed", wantText: "kept"},
		{name: "stop replaces the reply", source: "steps: [{do: text, text: kept}, {do: stop, message: other}]\n", wantStatus: "completed", wantText: "other"},
		{name: "stop interrupted", source: "steps: [{do: text, text: kept}, {do: stop, status: interrupted}]\n", wantStatus: "interrupted"},
		{name: "stop failed", source: "steps: [{do: stop, status: failed}]\n", wantStatus: "failed"},
		{name: "stop with an unknown status completes", source: "steps: [{do: stop, status: abandoned}]\n", wantStatus: "completed"},
		{name: "steps after a stop never play", source: "steps: [{do: stop}, {do: text, text: late}]\n", wantStatus: "completed"},
		{
			name:        "fail with an http status",
			source:      "steps: [{do: fail, reason: Not signed in, kind: '401', detail: login first}]\n",
			wantStatus:  "failed",
			wantInfo:    map[string]any{"httpConnectionFailed": map[string]any{"httpStatusCode": float64(401)}},
			wantDetails: "login first",
		},
		{
			name:       "fail with a named error",
			source:     "steps: [{do: fail, reason: limit, kind: usageLimitExceeded}]\n",
			wantStatus: "failed",
			wantInfo:   "usageLimitExceeded",
		},
		{
			name:       "fail without a reason",
			source:     "steps: [{do: fail}]\n",
			wantStatus: "failed",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			ended := testkit.Completion(messages)
			require.Equal(t, tc.wantStatus, ended["status"])
			require.Equal(t, tc.wantInfo, shape.At(ended["error"], "codexErrorInfo"))
			require.Equal(t, tc.wantDetails, shape.At(ended["error"], "additionalDetails"))
			require.Equal(t, tc.wantText, shape.At(ended, "items", 0, "text"))
		})
	}
}

func TestPlayControlHangEndsOnInterrupt(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		hanging      string
		wantMessages int
	}{
		{name: "hang", source: "steps: [{do: text, text: before}, {do: hang}, {do: text, text: never}]\n", hanging: "item/completed:agentMessage", wantMessages: 1},
		{name: "held compaction", source: "steps: [{do: compact, hold: true}]\n", hanging: "item/started:contextCompaction"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			turnID := r.StartTurn("go")
			messages := r.AwaitTrace(tc.hanging)
			r.Call("turn/interrupt", map[string]any{"threadId": r.Thread, "turnId": turnID})
			messages = append(messages, r.Collect()...)
			require.Equal(t, "interrupted", testkit.Completion(messages)["status"])
			require.Empty(t, testkit.Completion(messages)["items"])
			require.Len(t, testkit.Items(messages, "item/completed", "agentMessage"), tc.wantMessages)
		})
	}
}

func TestPlayControlSleepPaces(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: sleep, ms: 500}, {do: sleep, ms: 0}, {do: sleep, ms: 20}]\n")
	r.Begin()
	r.Turn("go")
	require.Equal(t, []int{500, 20}, r.Pauses.Recorded())
}

func TestPlayControlRepeat(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{name: "three times", source: "steps: [{do: repeat, times: 3, steps: [{do: text, text: r}]}]\n", want: 3},
		{name: "once by default", source: "steps: [{do: repeat, steps: [{do: text, text: r}]}]\n", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			require.Len(t, testkit.Items(r.Turn("go"), "item/completed", "agentMessage"), tc.want)
		})
	}
}

func TestPlayControlLoseSession(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: hi}, {do: lose-session}]\n")
	r.Begin()
	r.Turn("go")
	reply := r.Call("thread/resume", map[string]any{"threadId": r.Thread})
	require.EqualValues(t, -32600, reply.Error["code"])
	require.Contains(t, reply.Error["message"], "no rollout found for thread id "+r.Thread)
}
