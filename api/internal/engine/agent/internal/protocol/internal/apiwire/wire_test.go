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

	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func TestApidriverWire_AHealthyConnectionDoesNotOverflow(t *testing.T) {
	stdio, _ := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	assert.False(t, drv.Overflowed())
}

func TestApidriverWire_CloseClosesTheUnderlyingConnectionAndTheEvents(t *testing.T) {
	in, out, linePeer := peer.StdioPipe(t)
	go serveApidriverHandshake(linePeer, func(*peer.LinePeer) {})
	drv := startApidriver(t, loadApidriverCodex(t), jsonrpcconn.Stdio{In: in, Out: out}, nil)

	require.NoError(t, drv.Close())

	requireApidriverEventsClosed(t, drv)
	_, err := in.Write([]byte("{}\n"))
	require.ErrorIs(t, err, os.ErrClosed)
}

func scriptedApidriverServer(
	t *testing.T,
	script []apidriverScriptedCall,
) (
	stdio jsonrpcconn.Stdio,
	seen *[]string,
) {
	t.Helper()
	seen = &[]string{}
	stdio = fakeApidriverServer(t, func(linePeer *peer.LinePeer) {
		serveApidriverScript(t, linePeer, script, seen)
	})
	return stdio, seen
}

func startApidriver(
	t *testing.T,
	d *descriptor.Descriptor,
	stdio jsonrpcconn.Stdio,
	origin apiwire.Origin,
) *apiclient.Driver {
	t.Helper()
	drv, err := apiclient.Start(t.Context(), d, stdio, origin)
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
	linePeer *peer.LinePeer,
	afterInit func(linePeer *peer.LinePeer),
) {
	var hello apidriverRequest
	if linePeer.ReadJSON(&hello) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	if _, err := linePeer.Read(); err != nil {
		return
	}
	afterInit(linePeer)
}

func requireApidriverEventsClosed(
	t *testing.T,
	drv *apiclient.Driver,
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
	afterInit func(linePeer *peer.LinePeer),
) jsonrpcconn.Stdio {
	t.Helper()
	in, out, linePeer := peer.StdioPipe(t)
	go serveApidriverHandshake(linePeer, afterInit)
	return jsonrpcconn.Stdio{In: in, Out: out}
}

func serveApidriverScript(
	t *testing.T,
	linePeer *peer.LinePeer,
	script []apidriverScriptedCall,
	seen *[]string,
) {
	t.Helper()
	for _, step := range script {
		var req apidriverRequest
		if linePeer.ReadJSON(&req) != nil {
			return
		}
		assert.Equal(t, step.method, req.Method, "unexpected call")
		*seen = append(*seen, string(req.Params))
		if linePeer.WriteJSON(scriptedApidriverReply(req.ID, step)) != nil {
			return
		}
	}
	_, _ = linePeer.Read()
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
