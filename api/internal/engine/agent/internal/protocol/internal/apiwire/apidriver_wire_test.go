package apiwire_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestApidriverWire_AHealthyConnectionDoesNotOverflow(t *testing.T) {
	stdio, _ := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	assert.False(t, drv.Overflowed())
}

func TestApidriverWire_CloseClosesTheUnderlyingConnectionAndTheEvents(t *testing.T) {
	in, out, peer := testutil.StdioPipe(t)
	go serveApidriverHandshake(peer, func(*testutil.LinePeer) {})
	drv := startApidriver(t, loadApidriverCodex(t), jsonrpcconn.JSONRPCStdio{In: in, Out: out}, nil)

	require.NoError(t, drv.Close())

	requireApidriverEventsClosed(t, drv)
	_, err := in.Write([]byte("{}\n"))
	require.ErrorIs(t, err, os.ErrClosed)
}

func scriptedApidriverServer(
	t *testing.T,
	script []apidriverScriptedCall,
) (
	stdio jsonrpcconn.JSONRPCStdio,
	seen *[]string,
) {
	t.Helper()
	seen = &[]string{}
	stdio = fakeApidriverServer(t, func(peer *testutil.LinePeer) {
		serveApidriverScript(t, peer, script, seen)
	})
	return stdio, seen
}

func startApidriver(
	t *testing.T,
	d *descriptor.Descriptor,
	stdio jsonrpcconn.JSONRPCStdio,
	origin apiwire.ApidriverOrigin,
) *apiclient.ApidriverDriver {
	t.Helper()
	drv, err := apiclient.StartApidriver(t.Context(), d, stdio, origin)
	require.NoError(t, err)
	t.Cleanup(func() { _ = drv.Close() })
	return drv
}

func loadApidriverCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func serveApidriverHandshake(
	peer *testutil.LinePeer,
	afterInit func(peer *testutil.LinePeer),
) {
	var hello apidriverRequest
	if peer.ReadJSON(&hello) != nil {
		return
	}
	if peer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	if _, err := peer.Read(); err != nil {
		return
	}
	afterInit(peer)
}

func requireApidriverEventsClosed(
	t *testing.T,
	drv *apiclient.ApidriverDriver,
) {
	t.Helper()
	select {
	case _, ok := <-drv.Events():
		require.False(t, ok)
	case <-time.After(apidriverWait):
		t.Fatal("events never closed")
	}
}

type apidriverScriptedCall struct {
	method     string
	result     string
	errCode    int
	errMessage string
}

func fakeApidriverServer(
	t *testing.T,
	afterInit func(peer *testutil.LinePeer),
) jsonrpcconn.JSONRPCStdio {
	t.Helper()
	in, out, peer := testutil.StdioPipe(t)
	go serveApidriverHandshake(peer, afterInit)
	return jsonrpcconn.JSONRPCStdio{In: in, Out: out}
}

func serveApidriverScript(
	t *testing.T,
	peer *testutil.LinePeer,
	script []apidriverScriptedCall,
	seen *[]string,
) {
	t.Helper()
	for _, step := range script {
		var req apidriverRequest
		if peer.ReadJSON(&req) != nil {
			return
		}
		assert.Equal(t, step.method, req.Method, "unexpected call")
		*seen = append(*seen, string(req.Params))
		if peer.WriteJSON(scriptedApidriverReply(req.ID, step)) != nil {
			return
		}
	}
	_, _ = peer.Read()
}

type apidriverRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

const (
	apidriverWait   = 5 * time.Second
	turnCompletedFx = `{"method":"turn/completed","params":{"threadId":"th-1","turn":{"id":"tn-1","items":[],"status":"completed"}}}`
	itemStartedFx   = `{"method":"item/started","params":{"item":{"type":"userMessage","id":"i-1","content":[{"type":"text","text":"hi"}]},"threadId":"th-1","turnId":"tn-1"}}`
)

func scriptedApidriverReply(
	id json.RawMessage,
	step apidriverScriptedCall,
) map[string]any {
	if step.errCode == 0 {
		return map[string]any{"id": id, "result": json.RawMessage(step.result)}
	}
	return map[string]any{"id": id, "error": map[string]any{"code": step.errCode, "message": step.errMessage}}
}
