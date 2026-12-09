package protocol_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type apidriverLostCase struct {
	name       string
	script     []apidriverScriptedCall
	wantLost   bool
	wantErr    string
	wantSeen   int
	wantOrigin []string
}

func TestApidriverDispatch_SendsTheStructuredActionPayloadAfterEstablishing(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "thread/start", result: `{"thread":{"id":"t-9"}}`},
		{method: "turn/start", result: `{"turn":{"id":"turn-1","status":"inProgress"}}`},
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	out, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{
		"session_id": "", "cwd": apidriverCwd, "text": "hello there",
	})

	require.NoError(t, err)
	require.Equal(t, "t-9", out["session_id"])
	require.JSONEq(t, `{"threadId":"t-9","input":[{"type":"text","text":"hello there"}]}`, (*seen)[1])
}

func TestApidriverDispatch_AnEstablishedConnectionKeepsTheThreadItOpened(t *testing.T) {
	for _, sessionID := range []string{"t-old", "t-new"} {
		t.Run("caller names "+sessionID, func(t *testing.T) {
			stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
				{method: "thread/start", result: `{"thread":{"id":"t-new"}}`},
				{method: "turn/start", result: `{"turn":{"id":"turn-1"}}`},
				{method: "turn/start", result: `{"turn":{"id":"turn-2"}}`},
			})
			drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
			_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd, "text": "first"})
			require.NoError(t, err)

			out, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": sessionID, "cwd": apidriverCwd, "text": "second"})

			require.NoError(t, err)
			require.Equal(t, "t-new", out["session_id"])
			require.Len(t, *seen, 3, "the second message does not re-run thread/start")
			require.Contains(t, (*seen)[2], `"threadId":"t-new"`)
		})
	}
}

func readApidriverRequest(
	t *testing.T,
	peer *testutil.LinePeer,
) (req apidriverRequest) {
	t.Helper()
	assert.NoError(t, peer.ReadJSON(&req))
	return req
}

func respondApidriver(
	t *testing.T,
	peer *testutil.LinePeer,
	id json.RawMessage,
	result string,
) {
	t.Helper()
	assert.NoError(t, peer.WriteJSON(map[string]any{"id": id, "result": json.RawMessage(result)}))
}

func serveApidriverRace(
	t *testing.T,
	peer *testutil.LinePeer,
	secondStarted chan<- struct{},
	interruptParams chan<- string,
) {
	t.Helper()
	start := readApidriverRequest(t, peer)
	respondApidriver(t, peer, start.ID, `{"thread":{"id":"t-9"}}`)
	first := readApidriverRequest(t, peer)
	respondApidriver(t, peer, first.ID, `{"turn":{"id":"turn-1"}}`)
	second := readApidriverRequest(t, peer)
	close(secondStarted)
	interrupt := readApidriverRequest(t, peer)
	assert.Equal(t, "turn/interrupt", interrupt.Method)
	interruptParams <- string(interrupt.Params)
	respondApidriver(t, peer, interrupt.ID, `{}`)
	respondApidriver(t, peer, second.ID, `{"turn":{"id":"turn-2"}}`)
	_, _ = peer.Read()
}

func TestApidriverDispatch_AnInterruptRacingANewTurnStartNeverNamesThePreviousTurn(t *testing.T) {
	secondStarted := make(chan struct{})
	interruptParams := make(chan string, 1)
	stdio := fakeApidriverServer(t, func(peer *testutil.LinePeer) {
		serveApidriverRace(t, peer, secondStarted, interruptParams)
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd, "text": "first"})
	require.NoError(t, err)
	secondDone := make(chan error, 1)
	go func() {
		_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "t-9", "cwd": apidriverCwd, "text": "second"})
		secondDone <- err
	}()
	<-secondStarted

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.NotContains(t, <-interruptParams, `"turnId":"turn-1"`)
	require.NoError(t, <-secondDone)
}

func assertApidriverLostSession(
	t *testing.T,
	tc apidriverLostCase,
) {
	t.Helper()
	stdio, seen := scriptedApidriverServer(t, tc.script)
	origins := &apidriverOrigins{}
	drv := startApidriver(t, loadApidriverCodex(t), stdio, origins.claim)
	establishApidriverAtSpawn(t, drv)

	out, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{
		"session_id": "t-1", "cwd": apidriverCwd, "text": "are you there?",
	})

	assert.Len(t, *seen, tc.wantSeen)
	assert.Equal(t, tc.wantOrigin, origins.ids)
	assert.Zero(t, origins.open, "every claim is closed")
	if tc.wantLost || tc.wantErr != "" {
		require.Error(t, err)
		assert.Equal(t, tc.wantLost, errors.Is(err, protocol.ErrApidriverSessionLost))
		assert.Contains(t, err.Error(), tc.wantErr)
		return
	}
	require.NoError(t, err)
	require.Equal(t, "t-1", out["session_id"])
	require.Contains(t, (*seen)[2], `"threadId":"t-1"`)
	require.Contains(t, (*seen)[2], `"sandbox":"workspace-write"`, "recovery reuses the settings the connection was born with")
	require.Contains(t, (*seen)[3], `"are you there?"`)
}

func TestApidriverDispatch_ALostSession(t *testing.T) {
	tests := []apidriverLostCase{
		{
			name: "on turn start re-enters the same conversation and redelivers",
			script: []apidriverScriptedCall{
				{method: "thread/start", result: apidriverThreadStart},
				{method: "turn/start", errCode: apidriverLostCode, errMessage: apidriverLostOnTurn},
				{method: "thread/resume", result: apidriverThreadStart},
				{method: "turn/start", result: `{"turn":{"id":"turn-9"}}`},
			},
			wantSeen:   4,
			wantOrigin: []string{"t-1", "t-1"},
		},
		{
			name: "is lost once resume also refuses it",
			script: []apidriverScriptedCall{
				{method: "thread/start", result: apidriverThreadStart},
				{method: "turn/start", errCode: apidriverLostCode, errMessage: apidriverLostOnTurn},
				{method: "thread/resume", errCode: apidriverLostCode, errMessage: apidriverLostOnResume},
			},
			wantLost:   true,
			wantSeen:   3,
			wantOrigin: []string{"t-1"},
		},
		{
			name: "under an undeclared error code stays fatal",
			script: []apidriverScriptedCall{
				{method: "thread/start", result: apidriverThreadStart},
				{method: "turn/start", errCode: -32602, errMessage: "invalid params"},
			},
			wantErr:    "invalid params",
			wantSeen:   2,
			wantOrigin: []string{"t-1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverLostSession(t, tc) })
	}
}

func TestApidriverInjectAt_RunsTheDeclaredContextStepAfterResume(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "thread/resume", result: `{"thread":{"id":"sid-1"}}`},
		{method: "thread/inject_items", result: `{}`},
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": "sid-1", "cwd": apidriverCwd})
	require.NoError(t, err)

	err = drv.InjectAt(t.Context(), "context", map[string]string{
		"session_id": "sid-1", "context": "while you were away, this happened",
	})

	require.NoError(t, err)
	require.Len(t, *seen, 2, "InjectAt reaches the wire as its own call, after resume")
	require.JSONEq(t, `{"threadId":"sid-1","items":[{"type":"message","role":"user","content":[{"type":"input_text","text":"while you were away, this happened"}]}]}`, (*seen)[1])
}

func TestApidriverInjectAt_AnUndeclaredMomentIsANoop(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	err := drv.InjectAt(t.Context(), "resume", map[string]string{"session_id": "sid-1"})

	require.NoError(t, err)
	require.Empty(t, *seen, "an undeclared moment never reaches the wire")
}
