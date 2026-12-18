package lifecycle_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

const (
	testWait = 5 * time.Second
	testTick = 5 * time.Millisecond
)

func TestApiservePumpRunReportsALostConnection(t *testing.T) {
	conns := newConns()
	conn := newConn(t)
	conns.Set("r1", conn)
	pump := lifecycle.NewApiservePump(fakeHooks{}, fakeAnswers{}, failingAgents{}, lifecycle.NewConnlossHandler(conns))
	pump.Run(context.Background(), "r1", "codex", conn)
	conns.Drop("r1")
	require.Eventually(t, func() bool {
		return conn.LostReason() == exit.ConnectionLost
	}, testWait, testTick)
}

type refusingHooks struct{}

func (refusingHooks) Hook(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ []byte,
) (
	[]byte,
	string,
	error,
) {
	return nil, "", errors.New("cannot record")
}

type keyRecorder struct {
	keys chan string
}

func (keyRecorder) AnswerCapability(
	_ string,
) (
	answer.Capability,
	bool,
) {
	return answer.Capability{}, false
}

func (keyRecorder) ToolDenial(
	_ string,
) (
	string,
	bool,
) {
	return "", false
}

func (r keyRecorder) RenderAnswer(
	_ string,
	_ []byte,
	decision answer.Decision,
) (
	[]byte,
	error,
) {
	r.keys <- decision.Key
	return []byte(`{"refused":true}`), nil
}

type recordingAgents struct {
	answers keyRecorder
}

func (a recordingAgents) HookAgent(
	_ context.Context,
	_ session.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{Answers: a.answers}, nil
}

func TestApiservePumpRefusesAnUnrecordedAskWithTheEventsRefusalKey(t *testing.T) {
	tests := []struct {
		name string
		wire string
		want string
	}{
		{name: "permission denies", wire: "item/commandExecution/requestApproval", want: "deny"},
		{name: "elicitation declines", wire: "mcpServer/elicitation/request", want: "decline"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertRefusalReply(t, tc.wire, tc.want)
		})
	}
}

func assertRefusalReply(
	t *testing.T,
	wire string,
	want string,
) {
	t.Helper()
	replies := make(chan []byte, 1)
	conn := newConnServing(t, func(peer *testutil.LinePeer) {
		if peer.WriteJSON(map[string]any{"id": 7, "method": wire, "params": map[string]string{"reason": "why"}}) != nil {
			return
		}
		msg, _ := peer.Read()
		replies <- msg
	})
	answers := keyRecorder{keys: make(chan string, 1)}
	pump := lifecycle.NewApiservePump(
		refusingHooks{}, fakeAnswers{}, recordingAgents{answers: answers}, lifecycle.NewConnlossHandler(newConns()),
	)

	pump.Run(context.Background(), "r1", "codex", conn)

	require.Equal(t, want, <-answers.keys)
	var reply map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(<-replies, &reply))
	require.JSONEq(t, `{"refused":true}`, string(reply["result"]))
}
