package protocol_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type connScriptedCall struct {
	method string
	result string
}

type connRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func connScriptedServer(
	t *testing.T,
	script []connScriptedCall,
) (
	stdio jsonrpcconn.JSONRPCStdio,
	seenParams *[]string,
) {
	t.Helper()
	seen := make([]string, 0, len(script))
	in, out, peer := testutil.StdioPipe(t)
	go connServe(t, peer, script, &seen)
	return jsonrpcconn.JSONRPCStdio{In: in, Out: out}, &seen
}

func connServe(
	t *testing.T,
	peer *testutil.LinePeer,
	script []connScriptedCall,
	seen *[]string,
) {
	t.Helper()
	for i := -2; i < len(script); i++ {
		var req connRequest
		if peer.ReadJSON(&req) != nil {
			return
		}
		if i == -1 {
			continue
		}
		result := json.RawMessage(`{}`)
		if i >= 0 {
			assert.Equal(t, script[i].method, req.Method, "unexpected call reaching the wire")
			*seen = append(*seen, string(req.Params))
			result = json.RawMessage(script[i].result)
		}
		assert.NoError(t, peer.WriteJSON(map[string]any{"id": req.ID, "result": result}))
	}
}

func TestAPIConn_ForwardsEveryCallThroughToTheUnderlyingDriver(t *testing.T) {
	stdio, seen := connScriptedServer(t, []connScriptedCall{
		{method: "thread/resume", result: `{"thread":{"id":"sid-1"}}`},
		{method: "thread/inject_items", result: `{}`},
		{method: "turn/start", result: `{"turn":{"id":"turn-1"}}`},
	})
	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), stdio, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	out, err := conn.EstablishSession(t.Context(), "prompt", map[string]string{"session_id": "sid-1", "cwd": "/work"})
	require.NoError(t, err)
	assert.Equal(t, "sid-1", out["session_id"])

	err = conn.InjectAt(t.Context(), "context", map[string]string{
		"session_id": "sid-1", "context": "while you were away, this happened",
	})
	require.NoError(t, err)
	require.Len(t, *seen, 2)
	assert.Contains(t, (*seen)[1], `"threadId":"sid-1"`)
	assert.Contains(t, (*seen)[1], "while you were away, this happened")

	out, err = conn.Dispatch(t.Context(), "prompt", map[string]string{"session_id": "sid-1", "cwd": "/work", "text": "hi"})
	require.NoError(t, err)
	assert.Equal(t, "sid-1", out["session_id"])
	assert.Len(t, *seen, 3)
	assert.False(t, conn.Overflowed())
}

func TestAPIConn_InjectAtAnUndeclaredMomentNeverReachesTheWire(t *testing.T) {
	stdio, seen := connScriptedServer(t, nil)
	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), stdio, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	err = conn.InjectAt(t.Context(), "resume", map[string]string{"session_id": "sid-1"})

	require.NoError(t, err)
	assert.Empty(t, *seen)
}

func loadApidriverCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}
