package protocol_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const unmappedDescriptorYAML = `
id: neutral
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello }
spawn:
  cmd: x
  interactive_required: true
events:
  session_start:
    in: thread/started
    map: { session_id: thread.id }
`

func serveApidriverUnmapped(
	peer *testutil.LinePeer,
	replies chan<- map[string]json.RawMessage,
) {
	var hello apidriverRequest
	if peer.ReadJSON(&hello) != nil {
		return
	}
	if peer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	note := map[string]any{"method": "unmapped/note", "params": map[string]string{}}
	ask := map[string]any{"id": 9, "method": "unmapped/ask", "params": map[string]string{}}
	if peer.WriteJSON(note) != nil || peer.WriteJSON(ask) != nil {
		return
	}
	var reply map[string]json.RawMessage
	if peer.ReadJSON(&reply) == nil {
		replies <- reply
	}
}

func TestApidriverUnmapped_AServerRequestIsRefusedAsMethodNotFound(t *testing.T) {
	in, out, peer := testutil.StdioPipe(t)
	replies := make(chan map[string]json.RawMessage, 1)
	go serveApidriverUnmapped(peer, replies)
	startApidriver(t, parseApidriverDescriptor(t, unmappedDescriptorYAML), protocol.JSONRPCStdio{In: in, Out: out}, nil)

	select {
	case reply := <-replies:
		require.Equal(t, "9", string(reply["id"]), "the notification earned no reply")
		require.JSONEq(t, `{"code":-32601,"message":"method not found: unmapped/ask"}`, string(reply["error"]))
	case <-time.After(apidriverWait):
		t.Fatal("the unmapped request was never answered")
	}
}
