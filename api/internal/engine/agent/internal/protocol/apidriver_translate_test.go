package protocol_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

type apidriverFramesCase struct {
	name   string
	frames []string
}

type apidriverAskCase struct {
	wire string
	tool string
}

func writeApidriverFrames(
	peer *testutil.LinePeer,
	frames []string,
) {
	for _, frame := range frames {
		if peer.Write([]byte(frame)) != nil {
			return
		}
	}
	_, _ = peer.Read()
}

func assertApidriverDelivers(
	t *testing.T,
	tc apidriverFramesCase,
) {
	t.Helper()
	stdio := fakeApidriverServer(t, func(peer *testutil.LinePeer) { writeApidriverFrames(peer, tc.frames) })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	ev := nextApidriverEvent(t, drv)

	require.Equal(t, "turn_stop", ev.Canonical)
	require.Nil(t, ev.AskID)
	require.Contains(t, string(ev.Raw), "threadId")
}

func TestApidriverTranslate_DeliversCanonicalEventsAndSkipsMalformedFrames(t *testing.T) {
	tests := []apidriverFramesCase{
		{name: "a valid frame", frames: []string{turnCompletedFx}},
		{
			name:   "a malformed frame before a valid one",
			frames: []string{`{"method":"turn/completed","params":"not-an-object"}`, turnCompletedFx},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverDelivers(t, tc) })
	}
}

func serveApidriverAsk(
	peer *testutil.LinePeer,
	wire string,
	replies chan<- []byte,
) {
	ask := map[string]any{"id": 7, "method": wire, "params": map[string]string{"reason": "why"}}
	if peer.WriteJSON(ask) != nil {
		return
	}
	msg, _ := peer.Read()
	replies <- msg
}

func assertApidriverAsk(
	t *testing.T,
	tc apidriverAskCase,
) {
	t.Helper()
	replies := make(chan []byte, 1)
	stdio := fakeApidriverServer(t, func(peer *testutil.LinePeer) { serveApidriverAsk(peer, tc.wire, replies) })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	ev := nextApidriverEvent(t, drv)
	require.Equal(t, "permission", ev.Canonical)
	require.NotNil(t, ev.AskID)
	var params map[string]any
	require.NoError(t, json.Unmarshal(ev.Raw, &params))
	assert.Equal(t, tc.tool, params["tool"], "the tool identity comes from the matched wire method")
	require.NoError(t, drv.Reply(ev.AskID, []byte(`{"decision":"accept"}`)))

	var reply map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(<-replies, &reply))
	require.Equal(t, "7", string(reply["id"]))
	require.JSONEq(t, `{"decision":"accept"}`, string(reply["result"]))
}

func TestApidriverTranslate_AsksCarryAReplyChannelAndNameTheToolByWire(t *testing.T) {
	tests := []apidriverAskCase{
		{wire: "item/commandExecution/requestApproval", tool: "commandExecution"},
		{wire: "item/fileChange/requestApproval", tool: "fileChange"},
	}
	for _, tc := range tests {
		t.Run(tc.wire, func(t *testing.T) { assertApidriverAsk(t, tc) })
	}
}
