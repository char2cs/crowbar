package apiserve_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

const (
	testWait = 5 * time.Second
	testTick = 5 * time.Millisecond
)

func TestApiservePumpRunReportsALostConnection(t *testing.T) {
	conns := connfix.NewConns()
	connValue := connfix.NewConn(t)
	conns.Set("r1", connValue)
	pump := apiserve.NewPump(spawnrunfix.FakeHooks{}, spawnrunfix.FakeAnswers{}, sessionfix.FailingAgents{}, conn.NewConnlossHandler(conns))
	pump.Run(context.Background(), "r1", "codex", connValue)
	conns.Drop("r1")
	require.Eventually(t, func() bool {
		return connValue.LostReason() == model.AgentExitConnectionLost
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
	_ model.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{Answers: a.answers}, nil
}

func TestApiservePumpRefusesAnUnrecordedAskWithTheEventsRefusalKey(t *testing.T) {
	tests := []struct {
		name string
		Wire string
		want string
	}{
		{name: "permission denies", Wire: "item/commandExecution/requestApproval", want: "deny"},
		{name: "elicitation declines", Wire: "mcpServer/elicitation/request", want: "decline"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertRefusalReply(t, tc.Wire, tc.want)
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
	connValue := connfix.NewConnServing(t, func(linePeer *peer.LinePeer) {
		if linePeer.WriteJSON(map[string]any{"id": 7, "method": wire, "params": map[string]string{"reason": "why"}}) != nil {
			return
		}
		msg, _ := linePeer.Read()
		replies <- msg
	})
	answers := keyRecorder{keys: make(chan string, 1)}
	pump := apiserve.NewPump(
		refusingHooks{}, spawnrunfix.FakeAnswers{}, recordingAgents{answers: answers}, conn.NewConnlossHandler(connfix.NewConns()),
	)

	pump.Run(context.Background(), "r1", "codex", connValue)

	require.Equal(t, want, <-answers.keys)
	var reply map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(<-replies, &reply))
	require.JSONEq(t, `{"refused":true}`, string(reply["result"]))
}
